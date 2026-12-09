package github

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/yuler/gh-recap/internal/model"
)

func convertPR(pr gqlPullRequest, full bool) model.PullRequest {
	commitCount := pr.Commits.TotalCount
	if commitCount == 0 {
		commitCount = len(pr.Commits.Nodes)
	}

	var commits []model.Commit
	if full {
		commits = make([]model.Commit, 0, len(pr.Commits.Nodes))
		for _, n := range pr.Commits.Nodes {
			if n.Commit.OID == "" {
				continue
			}
			commits = append(commits, model.Commit{
				SHA:         n.Commit.OID,
				Message:     n.Commit.MessageHeadline,
				URL:         n.Commit.URL,
				CommittedAt: n.Commit.CommittedDate,
			})
		}
	}

	var files []string
	for _, f := range pr.Files.Nodes {
		files = append(files, f.Path)
	}

	body := ""
	if full {
		body = cleanBody(pr.Body, 360)
	}

	return model.PullRequest{
		Number:       pr.Number,
		Title:        pr.Title,
		State:        pr.State,
		URL:          pr.URL,
		CreatedAt:    pr.CreatedAt,
		MergedAt:     pr.MergedAt,
		UpdatedAt:    pr.UpdatedAt,
		Additions:    pr.Additions,
		Deletions:    pr.Deletions,
		ChangedFiles: pr.ChangedFiles,
		CommitCount:  commitCount,
		Body:         body,
		Commits:      commits,
		Files:        files,
	}
}

// allowRepo keeps every repository unless publicOnly is set, in which case private
// repositories are dropped. The default read is public and private.
func allowRepo(isPrivate, publicOnly bool) bool {
	return !publicOnly || !isPrivate
}

// inWindow reports whether ts falls inside [from, to], endpoints included.
func inWindow(ts, from, to time.Time) bool {
	return !ts.Before(from) && !ts.After(to)
}

// prInWindow decides whether an authored PR belongs to the collection window.
//
// GitHub's contributionsCollection returns a calendar day and ignores the clock.
// from/to are sent in the window timezone so that date is the local day; each
// PR is still re-checked against the exact window. A merged PR counts when it
// was merged in the window; an unmerged PR counts when it was opened or updated in it.
func prInWindow(pr model.PullRequest, from, to time.Time) bool {
	if pr.MergedAt != nil {
		return inWindow(*pr.MergedAt, from, to)
	}
	if inWindow(pr.CreatedAt, from, to) {
		return true
	}
	return inWindow(pr.UpdatedAt, from, to)
}

func matchesFilter(nameWithOwner, orgFilter, repoFilter string) bool {
	if repoFilter != "" {
		if strings.Contains(repoFilter, "/") {
			if !strings.EqualFold(nameWithOwner, repoFilter) {
				return false
			}
		} else {
			parts := strings.SplitN(nameWithOwner, "/", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[1], repoFilter) {
				return false
			}
		}
	}
	if orgFilter != "" {
		parts := strings.SplitN(nameWithOwner, "/", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], orgFilter) {
			return false
		}
	}
	return true
}

// keepRelease decides whether a release author survives the bot filter.
func keepRelease(author *restAuthor, ignoreBotReleases bool) bool {
	return !ignoreBotReleases || !isBotAuthor(author)
}

func isBotAuthor(author *restAuthor) bool {
	if author == nil {
		return false
	}
	return author.Type == "Bot" || isBotLogin(author.Login)
}

func isBotLogin(login string) bool {
	l := strings.ToLower(strings.TrimSpace(login))
	if l == "" {
		return false
	}
	return strings.HasSuffix(l, "[bot]") ||
		l == "dependabot" ||
		l == "github-actions" ||
		l == "renovate"
}

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	multiSpaceRe  = regexp.MustCompile(`\s+`)
	prSuffixRe    = regexp.MustCompile(`\(#(\d+)\)\s*$`)
)

func cleanBody(body string, maxRunes int) string {
	s := htmlCommentRe.ReplaceAllString(body, " ")
	s = multiSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ")
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return strings.TrimSpace(string(runes[:maxRunes])) + "…"
}

func firstLine(msg string) string {
	if idx := strings.IndexByte(msg, '\n'); idx >= 0 {
		return strings.TrimSpace(msg[:idx])
	}
	return strings.TrimSpace(msg)
}

func isNoiseMergeCommit(subject string, parentCount int, prs map[int]model.PullRequest) bool {
	if parentCount > 1 && (strings.HasPrefix(subject, "Merge pull request #") || strings.HasPrefix(subject, "Merge branch ")) {
		return true
	}
	// Deduplicate squash commits referencing a PR already captured in this repo.
	if m := prSuffixRe.FindStringSubmatch(subject); len(m) == 2 {
		var prNum int
		if _, err := fmt.Sscanf(m[1], "%d", &prNum); err == nil {
			if _, exists := prs[prNum]; exists {
				return true
			}
		}
	}
	return false
}

func repoActivityWeight(r model.RepoActivity) int {
	return len(r.PullRequests)*3 + len(r.DirectCommits) + len(r.Reviews)*2 + len(r.Issues)*2 + len(r.Releases)*3
}
