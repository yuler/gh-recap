package github

import (
	"strings"
	"testing"
)

func TestContributionCapWarningsRepoBuckets(t *testing.T) {
	contrib := &gqlContributionsCollection{}
	for i := 0; i < maxContributionRepos; i++ {
		contrib.CommitContributionsByRepository = append(contrib.CommitContributionsByRepository, struct {
			Repository    gqlRepo `json:"repository"`
			Contributions struct {
				TotalCount int `json:"totalCount"`
			} `json:"contributions"`
		}{})
	}
	got := contributionCapWarnings(contrib)
	if len(got) != 1 || !strings.HasPrefix(got[0], "cap:commit_repos:") {
		t.Fatalf("got %#v", got)
	}
}

func TestContributionCapWarningsPerRepoNodes(t *testing.T) {
	item := struct {
		Repository    gqlRepo `json:"repository"`
		Contributions struct {
			Nodes []struct {
				PullRequest gqlPullRequest `json:"pullRequest"`
			} `json:"nodes"`
		} `json:"contributions"`
	}{}
	item.Repository.NameWithOwner = "acme/app"
	item.Contributions.Nodes = make([]struct {
		PullRequest gqlPullRequest `json:"pullRequest"`
	}, maxContributionNodes)

	contrib := &gqlContributionsCollection{
		PullRequestContributionsByRepository: []struct {
			Repository    gqlRepo `json:"repository"`
			Contributions struct {
				Nodes []struct {
					PullRequest gqlPullRequest `json:"pullRequest"`
				} `json:"nodes"`
			} `json:"contributions"`
		}{item},
	}
	got := contributionCapWarnings(contrib)
	if len(got) != 1 || !strings.Contains(got[0], "cap:pull_request_contributions: acme/app") {
		t.Fatalf("got %#v", got)
	}
}

func TestContributionCapWarningsNone(t *testing.T) {
	if got := contributionCapWarnings(&gqlContributionsCollection{}); len(got) != 0 {
		t.Fatalf("expected no warnings, got %#v", got)
	}
}

func TestCapWarningShapes(t *testing.T) {
	cases := []struct {
		name string
		msg  string
		want string
	}{
		{"merged", mergedPRsCapWarning(), "cap:merged_prs:"},
		{"pr_commits", prCommitsCapWarning("o/r", 7, 150), "cap:pr_commits:"},
		{"direct", directCommitsCapWarning("o/r"), "cap:direct_commits:"},
		{"releases", releasesCapWarning("o/r"), "cap:releases:"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.HasPrefix(tc.msg, tc.want) {
				t.Fatalf("msg %q missing prefix %q", tc.msg, tc.want)
			}
			if !strings.Contains(tc.msg, "may be missing") && !strings.Contains(tc.msg, "dedup may leak") {
				t.Fatalf("expected human detail in %q", tc.msg)
			}
		})
	}
}

func TestRestPageCapDetection(t *testing.T) {
	// Mirrors the loop conditions in fetchDirectCommits / fetchReleases.
	cappedAtMax := func(page, maxPages, pageLen, pageSize int) bool {
		return pageLen >= pageSize && page == maxPages
	}
	if !cappedAtMax(maxCommitPages, maxCommitPages, restPageSize, restPageSize) {
		t.Fatal("full last commit page should count as capped")
	}
	if cappedAtMax(maxCommitPages, maxCommitPages, restPageSize-1, restPageSize) {
		t.Fatal("short last page should not count as capped")
	}
	if !cappedAtMax(maxReleasePages, maxReleasePages, restPageSize, restPageSize) {
		t.Fatal("full last release page should count as capped")
	}
}
