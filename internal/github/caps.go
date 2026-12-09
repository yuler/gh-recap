package github

import "fmt"

const (
	maxContributionRepos = 100
	maxContributionNodes = 100
	maxPRCommitNodes     = 100
	maxMergedPRResults   = maxMergedPRPages * 50 // 50 per page × 10 pages
	maxDirectCommits     = maxCommitPages * restPageSize
	maxReleasesPerRepo   = maxReleasePages * restPageSize
)

func contributionCapWarnings(contrib *gqlContributionsCollection) []string {
	if contrib == nil {
		return nil
	}
	var out []string
	if n := len(contrib.CommitContributionsByRepository); n >= maxContributionRepos {
		out = append(out, fmt.Sprintf(
			"cap:commit_repos: reached %d-repository limit; some repos with commits may be missing",
			maxContributionRepos,
		))
	}
	if n := len(contrib.PullRequestContributionsByRepository); n >= maxContributionRepos {
		out = append(out, fmt.Sprintf(
			"cap:pull_request_repos: reached %d-repository limit; some repos with PRs may be missing",
			maxContributionRepos,
		))
	}
	if n := len(contrib.PullRequestReviewContributionsByRepository); n >= maxContributionRepos {
		out = append(out, fmt.Sprintf(
			"cap:review_repos: reached %d-repository limit; some repos with reviews may be missing",
			maxContributionRepos,
		))
	}
	if n := len(contrib.IssueContributionsByRepository); n >= maxContributionRepos {
		out = append(out, fmt.Sprintf(
			"cap:issue_repos: reached %d-repository limit; some repos with issues may be missing",
			maxContributionRepos,
		))
	}

	for _, item := range contrib.PullRequestContributionsByRepository {
		if len(item.Contributions.Nodes) >= maxContributionNodes {
			out = append(out, fmt.Sprintf(
				"cap:pull_request_contributions: %s reached %d-contribution limit; some authored PRs may be missing",
				item.Repository.NameWithOwner, maxContributionNodes,
			))
		}
	}
	for _, item := range contrib.PullRequestReviewContributionsByRepository {
		if len(item.Contributions.Nodes) >= maxContributionNodes {
			out = append(out, fmt.Sprintf(
				"cap:review_contributions: %s reached %d-contribution limit; some reviews may be missing",
				item.Repository.NameWithOwner, maxContributionNodes,
			))
		}
	}
	for _, item := range contrib.IssueContributionsByRepository {
		if len(item.Contributions.Nodes) >= maxContributionNodes {
			out = append(out, fmt.Sprintf(
				"cap:issue_contributions: %s reached %d-contribution limit; some issues may be missing",
				item.Repository.NameWithOwner, maxContributionNodes,
			))
		}
	}
	return out
}

func mergedPRsCapWarning() string {
	return fmt.Sprintf(
		"cap:merged_prs: reached %d-result limit; some merged PRs may be missing",
		maxMergedPRResults,
	)
}

func prCommitsCapWarning(repo string, number, totalCount int) string {
	return fmt.Sprintf(
		"cap:pr_commits: %s#%d has %d commits; only first %d SHAs fetched (dedup may leak)",
		repo, number, totalCount, maxPRCommitNodes,
	)
}

func directCommitsCapWarning(repo string) string {
	return fmt.Sprintf(
		"cap:direct_commits: %s reached %d-commit page limit; some direct commits may be missing",
		repo, maxDirectCommits,
	)
}

func releasesCapWarning(repo string) string {
	return fmt.Sprintf(
		"cap:releases: %s reached %d-release page limit; some releases may be missing",
		repo, maxReleasesPerRepo,
	)
}
