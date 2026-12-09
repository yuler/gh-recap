package github

import (
	"testing"
	"time"

	"github.com/yuler/gh-recap/internal/model"
)

func TestContributionTimestampKeepsLocalDate(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	midnight := time.Date(2026, 12, 8, 0, 0, 0, 0, loc)
	got := contributionTimestamp(midnight)
	if got != "2026-12-08T00:00:00+08:00" {
		t.Fatalf("got %s", got)
	}
	if utc := midnight.UTC().Format(time.RFC3339); utc == got {
		t.Fatal("UTC formatting would shift the calendar date")
	}
}

func TestAllowRepo(t *testing.T) {
	if !allowRepo(true, false) || !allowRepo(false, false) {
		t.Fatal("default read should keep public and private repositories")
	}
	if !allowRepo(false, true) {
		t.Fatal("public repository should stay when --public is set")
	}
	if allowRepo(true, true) {
		t.Fatal("private repository should be dropped when --public is set")
	}
}

func TestMatchesFilter(t *testing.T) {
	if !matchesFilter("yuler/gh-recap", "", "") {
		t.Fatal("empty filters should match")
	}
	if !matchesFilter("yuler/gh-recap", "yuler", "") {
		t.Fatal("org filter should match")
	}
	if matchesFilter("yuler/gh-recap", "other", "") {
		t.Fatal("different org should not match")
	}
	if !matchesFilter("yuler/gh-recap", "", "gh-recap") {
		t.Fatal("short repo filter should match")
	}
	if !matchesFilter("yuler/gh-recap", "", "yuler/gh-recap") {
		t.Fatal("full repo filter should match")
	}
	if matchesFilter("yuler/gh-recap", "", "yuler/other") {
		t.Fatal("different repo should not match")
	}
}

func TestIsBotLogin(t *testing.T) {
	if !isBotLogin("dependabot[bot]") || !isBotLogin("github-actions") {
		t.Fatal("expected bot logins to be detected")
	}
	if isBotLogin("yuler") {
		t.Fatal("human login should not be treated as bot")
	}
}

func TestIsBotAuthor(t *testing.T) {
	if isBotAuthor(nil) {
		t.Fatal("nil author should not be treated as bot")
	}
	if !isBotAuthor(&restAuthor{Login: "release-please", Type: "Bot"}) {
		t.Fatal("author with Type=Bot should be detected")
	}
	if !isBotAuthor(&restAuthor{Login: "github-actions[bot]", Type: "User"}) {
		t.Fatal("author with bot login should be detected")
	}
	if isBotAuthor(&restAuthor{Login: "yuler", Type: "User"}) {
		t.Fatal("human author should not be treated as bot")
	}
}

func TestKeepRelease(t *testing.T) {
	bot := &restAuthor{Login: "github-actions[bot]", Type: "Bot"}
	human := &restAuthor{Login: "yuler", Type: "User"}

	if !keepRelease(bot, false) {
		t.Fatal("bot release should be included by default")
	}
	if keepRelease(bot, true) {
		t.Fatal("bot release should be dropped with --ignore-bot-releases")
	}
	if !keepRelease(human, false) || !keepRelease(human, true) {
		t.Fatal("human release should always be included")
	}
	if !keepRelease(nil, true) {
		t.Fatal("release without author metadata should be included")
	}
}

func TestCleanBody(t *testing.T) {
	raw := "<!-- template comment -->\n## Summary\n\nFixes   auth   bug\n"
	got := cleanBody(raw, 50)
	want := "## Summary Fixes auth bug"
	if got != want {
		t.Fatalf("cleanBody = %q, want %q", got, want)
	}

	truncated := cleanBody("abcdefghij", 5)
	if truncated != "abcde…" {
		t.Fatalf("truncated = %q, want %q", truncated, "abcde…")
	}
}

func TestIsNoiseMergeCommit(t *testing.T) {
	prs := map[int]model.PullRequest{
		42: {Number: 42, Title: "Add recap"},
	}
	if !isNoiseMergeCommit("Merge pull request #42 from yuler/feat", 2, prs) {
		t.Fatal("merge PR commit should be filtered")
	}
	if !isNoiseMergeCommit("✨ [core] Add recap (#42)", 1, prs) {
		t.Fatal("squash commit matching captured PR #42 should be filtered")
	}
	if isNoiseMergeCommit("✨ [core] Direct hotfix", 1, prs) {
		t.Fatal("normal direct commit should not be filtered")
	}
}

func TestPRInWindow(t *testing.T) {
	loc := time.UTC
	from := time.Date(2026, 12, 8, 0, 0, 0, 0, loc)
	to := from.Add(12 * time.Hour)
	at := func(hour int) time.Time { return from.Add(time.Duration(hour) * time.Hour) }
	ptr := func(ts time.Time) *time.Time { return &ts }

	cases := []struct {
		name string
		pr   model.PullRequest
		want bool
	}{
		{
			name: "merged inside window even when opened earlier",
			pr:   model.PullRequest{State: "MERGED", CreatedAt: at(-20), MergedAt: ptr(at(3))},
			want: true,
		},
		{
			name: "merged before window is dropped", // regression: PR #87 leaked into today's recap
			pr:   model.PullRequest{State: "MERGED", CreatedAt: at(-20), MergedAt: ptr(at(-2))},
			want: false,
		},
		{
			name: "open PR updated inside window stays",
			pr:   model.PullRequest{State: "OPEN", CreatedAt: at(-20), UpdatedAt: at(5)},
			want: true,
		},
		{
			name: "open PR untouched before window is dropped",
			pr:   model.PullRequest{State: "OPEN", CreatedAt: at(-20), UpdatedAt: at(-1)},
			want: false,
		},
		{
			name: "open PR created inside window stays",
			pr:   model.PullRequest{State: "OPEN", CreatedAt: at(2), UpdatedAt: at(2)},
			want: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := prInWindow(tc.pr, from, to); got != tc.want {
				t.Fatalf("prInWindow() = %v, want %v", got, tc.want)
			}
		})
	}
}
