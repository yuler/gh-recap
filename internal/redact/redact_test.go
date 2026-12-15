package redact

import (
	"strings"
	"testing"
	"time"

	"github.com/yuler/gh-recap/internal/model"
)

func TestRepoName(t *testing.T) {
	got := RepoName("yuler/secret-project", "yuler")
	if !strings.HasPrefix(got, "yuler/s") {
		t.Fatalf("own repo = %q, want prefix yuler/s", got)
	}
	if strings.Contains(got, "secret") || strings.Contains(got, "project") {
		t.Fatalf("own repo leaked secret text: %q", got)
	}

	// Case-insensitive match on selfUser
	gotCase := RepoName("Yuler/secret-project", "yuler")
	if !strings.HasPrefix(gotCase, "Yuler/s") {
		t.Fatalf("case-insensitive own repo = %q, want prefix Yuler/s", gotCase)
	}

	// Org repo masks both org and repo
	orgGot := RepoName("acme-corp/internal-api", "yuler")
	owner, repo, ok := strings.Cut(orgGot, "/")
	if !ok {
		t.Fatalf("org repo missing slash: %q", orgGot)
	}
	if !strings.HasPrefix(owner, "a") || strings.Contains(owner, "acme") {
		t.Fatalf("org owner = %q, want masked with leading 'a'", owner)
	}
	if !strings.HasPrefix(repo, "i") || strings.Contains(repo, "internal") {
		t.Fatalf("org repo = %q, want masked with leading 'i'", repo)
	}

	// Repo without slash
	bare := RepoName("secret-app", "yuler")
	if !strings.HasPrefix(bare, "s") || strings.Contains(bare, "secret") {
		t.Fatalf("bare repo = %q", bare)
	}
}

func TestMaskKeepFirstSingleRune(t *testing.T) {
	got := MaskKeepFirst("x")
	if strings.Contains(got, "x") {
		t.Fatalf("single-rune name should not leak: %q", got)
	}
}

func TestMaskTitle(t *testing.T) {
	cases := []struct {
		name       string
		in         string
		wantPrefix string
		forbid     []string
	}{
		{
			name:       "emoji and scope",
			in:         "✨ [billing] Add stripe webhook handler",
			wantPrefix: "✨ ",
			forbid:     []string{"billing", "stripe", "webhook", "Add"},
		},
		{
			name:       "conventional commit with scope",
			in:         "feat(auth)!: rotate jwt signing keys",
			wantPrefix: "feat!: ",
			forbid:     []string{"auth", "rotate", "jwt", "keys"},
		},
		{
			name:       "emoji plus conventional",
			in:         "🐛 fix(db): prevent connection leak",
			wantPrefix: "🐛 fix: ",
			forbid:     []string{"db", "prevent", "connection", "leak"},
		},
		{
			name:       "plain english",
			in:         "Refactor internal billing pipeline",
			wantPrefix: "",
			forbid:     []string{"Refactor", "internal", "billing", "pipeline"},
		},
		{
			name:       "cjk",
			in:         "修复支付回调超时问题",
			wantPrefix: "",
			forbid:     []string{"修复", "支付", "回调"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MaskTitle(tc.in)
			if tc.wantPrefix != "" && !strings.HasPrefix(got, tc.wantPrefix) {
				t.Fatalf("MaskTitle(%q) = %q, want prefix %q", tc.in, got, tc.wantPrefix)
			}
			for _, bad := range tc.forbid {
				if strings.Contains(got, bad) {
					t.Fatalf("MaskTitle(%q) = %q, leaked %q", tc.in, got, bad)
				}
			}
			// Deterministic
			if again := MaskTitle(tc.in); again != got {
				t.Fatalf("MaskTitle not deterministic: %q != %q", got, again)
			}
			// Contains mask runes
			hasMask := false
			for _, r := range got {
				if IsMaskRune(r) {
					hasMask = true
					break
				}
			}
			if !hasMask {
				t.Fatalf("MaskTitle(%q) = %q, expected mask runes", tc.in, got)
			}
		})
	}
}

func TestMaskPrivate(t *testing.T) {
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	recap := &model.Recap{
		SchemaVersion: model.SchemaVersion,
		User:          "yuler",
		From:          now,
		To:            now,
		Repos: []model.RepoActivity{
			{
				NameWithOwner: "yuler/gh-recap",
				URL:           "https://github.com/yuler/gh-recap",
				IsPrivate:     false,
				PullRequests: []model.PullRequest{
					{Number: 10, Title: "✨ Add public feature", URL: "https://github.com/yuler/gh-recap/pull/10", Additions: 50, Deletions: 10},
				},
			},
			{
				NameWithOwner: "acme/secret-core",
				URL:           "https://github.com/acme/secret-core",
				IsPrivate:     true,
				PullRequests: []model.PullRequest{
					{
						Number: 42, Title: "feat(billing): launch secret plan", State: "MERGED",
						URL: "https://github.com/acme/secret-core/pull/42",
						Additions: 120, Deletions: 35, ChangedFiles: 4, CommitCount: 2,
						Body:  "Detailed secret PR body",
						Files: []string{"internal/billing/secret.go"},
						Commits: []model.Commit{
							{SHA: "abcdef1234567", Message: "wire stripe secret", URL: "https://github.com/acme/secret-core/commit/abcdef1"},
						},
					},
				},
				DirectCommits: []model.Commit{
					{SHA: "1234567890abc", Message: "hotfix prod key", URL: "https://github.com/acme/secret-core/commit/1234567", Files: []string{"prod.yaml"}},
				},
				Reviews: []model.ReviewActivity{
					{PRNumber: 99, PRTitle: "fix: hide internal endpoint", PRURL: "https://github.com/acme/secret-core/pull/99", PRAuthor: "alice", State: "APPROVED"},
				},
				Issues: []model.Issue{
					{Number: 7, Title: "Customer outage report", State: "OPEN", URL: "https://github.com/acme/secret-core/issues/7"},
				},
				Releases: []model.Release{
					{TagName: "v2.3.0", Name: "Secret Codename", URL: "https://github.com/acme/secret-core/releases/tag/v2.3.0"},
				},
			},
		},
	}
	recap.ComputeSummary()

	MaskPrivate(recap)

	// Public repo untouched
	pub := recap.Repos[0]
	if pub.NameWithOwner != "yuler/gh-recap" || pub.PullRequests[0].Title != "✨ Add public feature" || pub.URL == "" {
		t.Fatalf("public repo was modified: %+v", pub)
	}

	// Private repo masked
	priv := recap.Repos[1]
	if strings.Contains(priv.NameWithOwner, "acme") || strings.Contains(priv.NameWithOwner, "secret") {
		t.Fatalf("private repo name leaked: %q", priv.NameWithOwner)
	}
	if priv.URL != "" {
		t.Fatalf("private repo URL not cleared: %q", priv.URL)
	}
	pr := priv.PullRequests[0]
	if pr.Number != 42 || pr.Additions != 120 || pr.Deletions != 35 || pr.State != "MERGED" {
		t.Fatalf("PR stats/meta changed: %+v", pr)
	}
	if pr.URL != "" || pr.Body != "" || len(pr.Files) != 0 {
		t.Fatalf("PR sensitive fields not cleared: %+v", pr)
	}
	if !strings.HasPrefix(pr.Title, "feat: ") || strings.Contains(pr.Title, "billing") || strings.Contains(pr.Title, "secret") {
		t.Fatalf("PR title not properly masked: %q", pr.Title)
	}
	if strings.Contains(pr.Commits[0].Message, "stripe") || pr.Commits[0].URL != "" || pr.Commits[0].SHA != "abcdef1234567" {
		t.Fatalf("PR commit not properly masked: %+v", pr.Commits[0])
	}
	if strings.Contains(priv.DirectCommits[0].Message, "hotfix") || priv.DirectCommits[0].URL != "" || len(priv.DirectCommits[0].Files) != 0 {
		t.Fatalf("direct commit not properly masked: %+v", priv.DirectCommits[0])
	}
	rev := priv.Reviews[0]
	if rev.PRURL != "" || strings.Contains(rev.PRTitle, "endpoint") || strings.Contains(rev.PRAuthor, "alice") || !strings.HasPrefix(rev.PRAuthor, "a") {
		t.Fatalf("review not properly masked: %+v", rev)
	}
	iss := priv.Issues[0]
	if iss.Number != 7 || iss.URL != "" || strings.Contains(iss.Title, "outage") {
		t.Fatalf("issue not properly masked: %+v", iss)
	}
	rel := priv.Releases[0]
	if rel.TagName != "v2.3.0" || rel.URL != "" || strings.Contains(rel.Name, "Codename") {
		t.Fatalf("release not properly masked: %+v", rel)
	}
}
