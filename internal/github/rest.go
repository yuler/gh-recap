package github

import (
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/yuler/gh-recap/internal/model"
)

const (
	restPageSize    = 100
	maxCommitPages  = 10
	maxReleasePages = 5

	// commitStatsWorkers bounds concurrent per-commit stats requests within one repo.
	commitStatsWorkers = 8
)

type restAuthor struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type restCommit struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	Commit  struct {
		Message string `json:"message"`
		Author  struct {
			Date time.Time `json:"date"`
		} `json:"author"`
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
	Author  *restAuthor `json:"author"`
	Parents []struct {
		SHA string `json:"sha"`
	} `json:"parents"`
}

func (c *Collector) fetchDirectCommits(
	repoName, login string,
	from, to time.Time,
	prCommitSHAs map[string]struct{},
	prs map[int]model.PullRequest,
) ([]model.Commit, bool, error) {
	var (
		direct []model.Commit
		capped bool
	)
	for page := 1; page <= maxCommitPages; page++ {
		params := url.Values{}
		params.Set("author", login)
		params.Set("since", from.UTC().Format(time.RFC3339))
		params.Set("until", to.UTC().Format(time.RFC3339))
		params.Set("per_page", strconv.Itoa(restPageSize))
		params.Set("page", strconv.Itoa(page))

		endpoint := fmt.Sprintf("repos/%s/commits?%s", repoName, params.Encode())
		var raw []restCommit
		if err := c.rest.Get(endpoint, &raw); err != nil {
			return direct, capped, err
		}

		for _, rc := range raw {
			if isBotAuthor(rc.Author) {
				continue
			}
			if _, inPR := prCommitSHAs[rc.SHA]; inPR {
				continue
			}
			subject := firstLine(rc.Commit.Message)
			if isNoiseMergeCommit(subject, len(rc.Parents), prs) {
				continue
			}
			ts := rc.Commit.Author.Date
			if ts.IsZero() {
				ts = rc.Commit.Committer.Date
			}
			direct = append(direct, model.Commit{
				SHA:         rc.SHA,
				Message:     subject,
				URL:         rc.HTMLURL,
				CommittedAt: ts,
			})
		}

		if len(raw) < restPageSize {
			break
		}
		if page == maxCommitPages {
			capped = true
		}
	}
	return direct, capped, nil
}

type restCommitStats struct {
	Stats struct {
		Additions int `json:"additions"`
		Deletions int `json:"deletions"`
	} `json:"stats"`
}

// fillCommitStats sets Additions/Deletions on each commit. The commit list endpoint
// omits stats, so each commit is fetched individually. It returns how many
// commits could not be fetched; those keep zero stats.
func (c *Collector) fillCommitStats(repoName string, commits []model.Commit) int {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		failed int
		sem    = make(chan struct{}, commitStatsWorkers)
	)
	for i := range commits {
		wg.Add(1)
		sem <- struct{}{}
		go func(cm *model.Commit) {
			defer wg.Done()
			defer func() { <-sem }()
			var raw restCommitStats
			if err := c.rest.Get(fmt.Sprintf("repos/%s/commits/%s", repoName, cm.SHA), &raw); err != nil {
				mu.Lock()
				failed++
				mu.Unlock()
				return
			}
			cm.Additions = raw.Stats.Additions
			cm.Deletions = raw.Stats.Deletions
		}(&commits[i])
	}
	wg.Wait()
	return failed
}

type restRelease struct {
	TagName     string      `json:"tag_name"`
	Name        string      `json:"name"`
	HTMLURL     string      `json:"html_url"`
	Draft       bool        `json:"draft"`
	Prerelease  bool        `json:"prerelease"`
	PublishedAt time.Time   `json:"published_at"`
	Author      *restAuthor `json:"author"`
}

func (c *Collector) fetchReleases(repoName string, from, to time.Time, ignoreBotReleases bool) ([]model.Release, bool, error) {
	var (
		out    []model.Release
		capped bool
	)
	for page := 1; page <= maxReleasePages; page++ {
		endpoint := fmt.Sprintf("repos/%s/releases?per_page=%d&page=%d", repoName, restPageSize, page)
		var raw []restRelease
		if err := c.rest.Get(endpoint, &raw); err != nil {
			return out, capped, err
		}

		reachedOlder := false
		for _, r := range raw {
			if r.Draft || r.PublishedAt.IsZero() {
				continue
			}
			if !keepRelease(r.Author, ignoreBotReleases) {
				continue
			}
			if r.PublishedAt.Before(from) {
				reachedOlder = true
				continue
			}
			if !r.PublishedAt.After(to) {
				out = append(out, model.Release{
					TagName:      r.TagName,
					Name:         r.Name,
					URL:          r.HTMLURL,
					PublishedAt:  r.PublishedAt,
					IsPrerelease: r.Prerelease,
				})
			}
		}

		if len(raw) < restPageSize || reachedOlder {
			break
		}
		if page == maxReleasePages {
			capped = true
		}
	}
	return out, capped, nil
}
