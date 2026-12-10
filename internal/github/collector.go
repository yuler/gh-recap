package github

// GraphQL queries/types live in graphql.go; REST fetching in rest.go; normalization and filters in filter.go.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/yuler/gh-recap/internal/model"
)

// Options controls what activities the collector fetches.
type Options struct {
	User         string
	Org          string
	Repo         string
	From         time.Time
	To           time.Time
	Timezone     string
	IncludeFiles bool
	// Full fetches PR bodies and commit messages. Simple mode keeps counts/SHAs only.
	Full bool
	// PublicOnly drops private repositories. The default reads public and private.
	PublicOnly bool
	// IgnoreBotReleases drops bot-authored releases. Default includes them.
	IgnoreBotReleases bool
	// Progress, when set, receives stage updates while Collect runs.
	Progress func(Progress)
}

// Collector gathers and normalizes GitHub activities via GraphQL and REST.
type Collector struct {
	gql  *api.GraphQLClient
	rest *api.RESTClient
}

// NewCollector creates a Collector reusing the active gh CLI authentication.
func NewCollector() (*Collector, error) {
	gql, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("create GraphQL client: %w", err)
	}
	rest, err := api.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("create REST client: %w", err)
	}
	return &Collector{gql: gql, rest: rest}, nil
}

// Collect fetches, deduplicates, and groups all GitHub activities in the window.
func (c *Collector) Collect(ctx context.Context, opts Options) (*model.Recap, error) {
	progress := newProgress(opts.Progress)
	progress.emit(Progress{Stage: StageUser})
	login := strings.TrimSpace(opts.User)
	if login == "" || login == "@me" {
		var err error
		login, err = c.viewerLogin()
		if err != nil {
			return nil, fmt.Errorf("resolve authenticated user: %w", err)
		}
	}

	progress.emit(Progress{Stage: StageUser, Done: true, Detail: login})

	full := opts.Full || opts.IncludeFiles

	progress.emit(Progress{Stage: StageContributions})
	contrib, err := c.fetchContributions(login, opts.From, opts.To, opts.IncludeFiles, full)
	if err != nil {
		return nil, fmt.Errorf("fetch contributions: %w", err)
	}

	var (
		warningsMu sync.Mutex
		warnings   []string
	)
	addWarning := func(msg string) {
		warningsMu.Lock()
		warnings = append(warnings, msg)
		warningsMu.Unlock()
	}

	for _, w := range contributionCapWarnings(contrib) {
		addWarning(w)
	}

	type repoState struct {
		activity     *model.RepoActivity
		prByNum      map[int]model.PullRequest
		prCommitSHAs map[string]struct{}
		hasCommits   bool
	}

	warnedPRCommits := make(map[string]struct{})

	repos := make(map[string]*repoState)
	ensureRepo := func(nameWithOwner, repoURL string, isPrivate bool) *repoState {
		if !allowRepo(isPrivate, opts.PublicOnly) || !matchesFilter(nameWithOwner, opts.Org, opts.Repo) {
			return nil
		}
		rs, ok := repos[nameWithOwner]
		if !ok {
			rs = &repoState{
				activity: &model.RepoActivity{
					NameWithOwner: nameWithOwner,
					URL:           repoURL,
					IsPrivate:     isPrivate,
				},
				prByNum:      make(map[int]model.PullRequest),
				prCommitSHAs: make(map[string]struct{}),
			}
			repos[nameWithOwner] = rs
		}
		return rs
	}

	// 1. Repositories with commits
	commitTotal := 0
	for _, item := range contrib.CommitContributionsByRepository {
		rs := ensureRepo(item.Repository.NameWithOwner, item.Repository.URL, item.Repository.IsPrivate)
		if rs != nil && item.Contributions.TotalCount > 0 {
			rs.hasCommits = true
			commitTotal += item.Contributions.TotalCount
		}
	}

	// 2. Authored PRs from contributionsCollection
	addPR := func(repoName, repoURL string, isPrivate bool, pr gqlPullRequest) {
		rs := ensureRepo(repoName, repoURL, isPrivate)
		if rs == nil {
			return
		}
		if pr.Commits.TotalCount > maxPRCommitNodes {
			key := fmt.Sprintf("%s#%d", repoName, pr.Number)
			if _, seen := warnedPRCommits[key]; !seen {
				warnedPRCommits[key] = struct{}{}
				addWarning(prCommitsCapWarning(repoName, pr.Number, pr.Commits.TotalCount))
			}
		}
		mpr := convertPR(pr, full)
		rs.prByNum[mpr.Number] = mpr
		for _, n := range pr.Commits.Nodes {
			if n.Commit.OID != "" {
				rs.prCommitSHAs[n.Commit.OID] = struct{}{}
			}
		}
		for _, cm := range mpr.Commits {
			rs.prCommitSHAs[cm.SHA] = struct{}{}
		}
		if pr.MergeCommit != nil && pr.MergeCommit.OID != "" {
			rs.prCommitSHAs[pr.MergeCommit.OID] = struct{}{}
		}
	}

	for _, item := range contrib.PullRequestContributionsByRepository {
		for _, node := range item.Contributions.Nodes {
			// contributionsCollection is day-aggregated and ignores the exact
			// from/to, so re-check each PR against the real window.
			if !prInWindow(convertPR(node.PullRequest, full), opts.From, opts.To) {
				continue
			}
			addPR(item.Repository.NameWithOwner, item.Repository.URL, item.Repository.IsPrivate, node.PullRequest)
		}
	}

	// 4. PR Reviews (keep all reviews submitted by the user, including reviews of bot PRs)
	for _, item := range contrib.PullRequestReviewContributionsByRepository {
		rs := ensureRepo(item.Repository.NameWithOwner, item.Repository.URL, item.Repository.IsPrivate)
		if rs == nil {
			continue
		}
		seenReview := make(map[string]struct{})
		for _, node := range item.Contributions.Nodes {
			if !inWindow(node.PullRequestReview.SubmittedAt, opts.From, opts.To) {
				continue
			}
			prAuthor := ""
			if node.PullRequest.Author != nil {
				prAuthor = node.PullRequest.Author.Login
			}
			key := fmt.Sprintf("%d:%s", node.PullRequest.Number, node.PullRequestReview.State)
			if _, dup := seenReview[key]; dup {
				continue
			}
			seenReview[key] = struct{}{}
			rs.activity.Reviews = append(rs.activity.Reviews, model.ReviewActivity{
				PRNumber:    node.PullRequest.Number,
				PRTitle:     node.PullRequest.Title,
				PRURL:       node.PullRequest.URL,
				PRAuthor:    prAuthor,
				State:       node.PullRequestReview.State,
				SubmittedAt: node.PullRequestReview.SubmittedAt,
			})
		}
	}

	// 5. Issues
	for _, item := range contrib.IssueContributionsByRepository {
		rs := ensureRepo(item.Repository.NameWithOwner, item.Repository.URL, item.Repository.IsPrivate)
		if rs == nil {
			continue
		}
		for _, node := range item.Contributions.Nodes {
			if !inWindow(node.Issue.CreatedAt, opts.From, opts.To) {
				continue
			}
			rs.activity.Issues = append(rs.activity.Issues, model.Issue{
				Number:    node.Issue.Number,
				Title:     node.Issue.Title,
				State:     node.Issue.State,
				URL:       node.Issue.URL,
				CreatedAt: node.Issue.CreatedAt,
			})
		}
	}

	if opts.Progress != nil {
		var nPR, nReview, nIssue int
		for _, rs := range repos {
			nPR += len(rs.prByNum)
			nReview += len(rs.activity.Reviews)
			nIssue += len(rs.activity.Issues)
		}
		progress.emit(Progress{Stage: StageContributions, Done: true, Detail: countLabel(
			count{commitTotal, "commit"}, count{nPR, "PR"}, count{nReview, "review"}, count{nIssue, "issue"},
		)})
	}

	// Merged PRs in window (catches PRs opened earlier and merged today).
	// Runs after the contribution steps so the log reads in order; addPR
	// overwrites by PR number, so the merge order matches the old flow.
	progress.emit(Progress{Stage: StageMergedPRs})
	mergedPRs, mergedCapped, err := c.fetchMergedPRs(login, opts.From, opts.To, opts.IncludeFiles, full, opts.PublicOnly)
	if err != nil {
		addWarning(fmt.Sprintf("fetch merged PRs: %v", err))
	}
	if mergedCapped {
		addWarning(mergedPRsCapWarning())
	}
	mergedInWindow := 0
	for _, pr := range mergedPRs {
		mpr := convertPR(pr.gqlPullRequest, full)
		if !prInWindow(mpr, opts.From, opts.To) {
			continue
		}
		if allowRepo(pr.Repository.IsPrivate, opts.PublicOnly) && matchesFilter(pr.Repository.NameWithOwner, opts.Org, opts.Repo) {
			mergedInWindow++
		}
		addPR(pr.Repository.NameWithOwner, pr.Repository.URL, pr.Repository.IsPrivate, pr.gqlPullRequest)
	}

	progress.emit(Progress{Stage: StageMergedPRs, Done: true, Detail: countLabel(count{mergedInWindow, "PR"})})

	// 6. Concurrent per-repo enrichment: direct commits (deduplicated) + releases
	var (
		wg        sync.WaitGroup
		doneMu    sync.Mutex
		completed int
	)
	sem := make(chan struct{}, 6)
	progress.emit(Progress{Stage: StageRepos, Total: len(repos)})

	for name, rs := range repos {
		wg.Add(1)
		go func(repoName string, state *repoState) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			if state.hasCommits {
				commits, commitsCapped, err := c.fetchDirectCommits(repoName, login, opts.From, opts.To, state.prCommitSHAs, state.prByNum)
				if err != nil {
					addWarning(fmt.Sprintf("%s: fetch direct commits: %v", repoName, err))
				}
				if commitsCapped {
					addWarning(directCommitsCapWarning(repoName))
				}
				if failed := c.fillCommitStats(repoName, commits); failed > 0 {
					addWarning(fmt.Sprintf("%s: diff stats unavailable for %d of %d direct commits", repoName, failed, len(commits)))
				}
				state.activity.DirectCommits = commits
			}

			releases, releasesCapped, err := c.fetchReleases(repoName, opts.From, opts.To, opts.IgnoreBotReleases)
			if err != nil {
				addWarning(fmt.Sprintf("%s: fetch releases: %v", repoName, err))
			}
			if releasesCapped {
				addWarning(releasesCapWarning(repoName))
			}
			state.activity.Releases = releases

			doneMu.Lock()
			completed++
			n := completed
			doneMu.Unlock()
			progress.emit(Progress{
				Stage: StageRepos, Done: true, Repo: repoName, Private: state.activity.IsPrivate,
				Completed: n, Total: len(repos),
				Detail: countLabel(
					count{len(state.prByNum), "PR"},
					count{len(state.activity.DirectCommits), "commit"},
					count{len(state.activity.Reviews), "review"},
					count{len(state.activity.Issues), "issue"},
					count{len(releases), "release"},
				),
			})
		}(name, rs)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("collect enrichment cancelled: %w", err)
	}

	// 7. Assemble and sort final RepoActivity slice
	var resultRepos []model.RepoActivity
	for _, rs := range repos {
		for _, pr := range rs.prByNum {
			rs.activity.PullRequests = append(rs.activity.PullRequests, pr)
		}
		sort.Slice(rs.activity.PullRequests, func(i, j int) bool {
			return rs.activity.PullRequests[i].Number > rs.activity.PullRequests[j].Number
		})
		sort.Slice(rs.activity.Reviews, func(i, j int) bool {
			return rs.activity.Reviews[i].SubmittedAt.After(rs.activity.Reviews[j].SubmittedAt)
		})
		sort.Slice(rs.activity.DirectCommits, func(i, j int) bool {
			return rs.activity.DirectCommits[i].CommittedAt.After(rs.activity.DirectCommits[j].CommittedAt)
		})
		sort.Slice(rs.activity.Issues, func(i, j int) bool {
			return rs.activity.Issues[i].Number > rs.activity.Issues[j].Number
		})
		sort.Slice(rs.activity.Releases, func(i, j int) bool {
			return rs.activity.Releases[i].PublishedAt.After(rs.activity.Releases[j].PublishedAt)
		})

		if repoActivityWeight(*rs.activity) > 0 {
			resultRepos = append(resultRepos, *rs.activity)
		}
	}

	sort.Slice(resultRepos, func(i, j int) bool {
		wi, wj := repoActivityWeight(resultRepos[i]), repoActivityWeight(resultRepos[j])
		if wi != wj {
			return wi > wj
		}
		return resultRepos[i].NameWithOwner < resultRepos[j].NameWithOwner
	})

	sort.Strings(warnings)

	recap := &model.Recap{
		SchemaVersion: model.SchemaVersion,
		User:          login,
		From:          opts.From,
		To:            opts.To,
		Timezone:      opts.Timezone,
		Repos:         resultRepos,
		Warnings:      warnings,
	}
	recap.ComputeSummary()
	return recap, nil
}

func (c *Collector) viewerLogin() (string, error) {
	var resp struct {
		Viewer struct {
			Login string `json:"login"`
		} `json:"viewer"`
	}
	if err := c.gql.Do(`query { viewer { login } }`, nil, &resp); err != nil {
		return "", err
	}
	if resp.Viewer.Login == "" {
		return "", fmt.Errorf("empty viewer login")
	}
	return resp.Viewer.Login, nil
}
