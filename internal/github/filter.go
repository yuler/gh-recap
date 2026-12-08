package github

import (
	"fmt"
	"regexp"
	"strings"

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
