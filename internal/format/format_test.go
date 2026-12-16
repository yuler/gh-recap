package format

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/yuler/gh-recap/internal/model"
)

func sampleRecap() *model.Recap {
	loc := time.FixedZone("CST", 8*3600)
	recap := &model.Recap{
		SchemaVersion: model.SchemaVersion,
		User:          "yuler",
		From:          time.Date(2026, 12, 8, 0, 0, 0, 0, loc),
		To:            time.Date(2026, 12, 8, 22, 0, 0, 0, loc),
		Timezone:      "CST",
		Repos: []model.RepoActivity{
			{
				NameWithOwner: "yuler/gh-recap",
				URL:           "https://github.com/yuler/gh-recap",
				IsPrivate:     true,
				PullRequests: []model.PullRequest{
					{
						Number:       1,
						Title:        "Init collector",
						State:        "MERGED",
						URL:          "https://github.com/yuler/gh-recap/pull/1",
						Additions:    120,
						Deletions:    10,
						ChangedFiles: 4,
						CommitCount:  1,
						Body:         "Adds GraphQL collector",
						Commits: []model.Commit{
							{SHA: "abcdef1234567890", Message: "feat: add collector"},
						},
					},
				},
			},
		},
	}
	recap.ComputeSummary()
	return recap
}

func TestMarkdownSimpleAndFull(t *testing.T) {
	recap := sampleRecap()

	var simple bytes.Buffer
	if err := Markdown(&simple, recap, Options{}); err != nil {
		t.Fatalf("simple Markdown failed: %v", err)
	}
	simpleOut := simple.String()
	for _, want := range []string{
		"# GitHub Recap — @yuler",
		"yuler/gh-recap",
		"**[#1](https://github.com/yuler/gh-recap/pull/1)** `MERGED` **Init collector** · `+120`/`-10` · 4 files · 1 commit",
		"active repos 1 · PRs 1 · merged 1 · reviews 0 · commits 1 · issues 0 · releases 0",
	} {
		if !strings.Contains(simpleOut, want) {
			t.Errorf("simple markdown missing %q:\n%s", want, simpleOut)
		}
	}
	if strings.Contains(simpleOut, "Adds GraphQL collector") {
		t.Fatalf("simple markdown should omit PR body:\n%s", simpleOut)
	}
	if strings.Contains(simpleOut, "feat: add collector") {
		t.Fatalf("simple markdown should omit commit list:\n%s", simpleOut)
	}
	if strings.Contains(simpleOut, "{{{") || strings.Contains(simpleOut, "vim:") {
		t.Fatalf("simple markdown should omit vim fold markers and modeline:\n%s", simpleOut)
	}

	var full bytes.Buffer
	if err := Markdown(&full, recap, Options{Full: true}); err != nil {
		t.Fatalf("full Markdown failed: %v", err)
	}
	fullOut := full.String()
	for _, want := range []string{
		"**[#1](https://github.com/yuler/gh-recap/pull/1)** `MERGED` **Init collector** · `+120`/`-10` · 4 files · 1 commit <!-- {{{1 -->\n",
		"  - Adds GraphQL collector\n",
		"  - 1 commit\n",
		"    - `abcdef1` feat: add collector <!-- }}}1 -->\n",
		"<!-- vim: set foldmethod=marker foldlevel=0 nolinebreak: -->\n",
	} {
		if !strings.Contains(fullOut, want) {
			t.Errorf("full markdown missing %q:\n%s", want, fullOut)
		}
	}

	var js bytes.Buffer
	if err := JSON(&js, recap); err != nil {
		t.Fatalf("JSON failed: %v", err)
	}
	var decoded model.Recap
	if err := json.Unmarshal(js.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if decoded.SchemaVersion != model.SchemaVersion {
		t.Fatalf("schema_version = %d, want %d", decoded.SchemaVersion, model.SchemaVersion)
	}
	if !strings.Contains(js.String(), `"schema_version": 1`) {
		t.Fatalf("JSON missing schema_version field:\n%s", js.String())
	}
	if decoded.Summary.PRsMerged != 1 || decoded.Summary.Additions != 120 {
		t.Fatalf("unexpected decoded summary: %+v", decoded.Summary)
	}
}

func TestMarkdownAggregatesReleases(t *testing.T) {
	recap := &model.Recap{
		User: "yuler",
		Repos: []model.RepoActivity{
			{
				NameWithOwner: "yuler/airvoice",
				URL:           "https://github.com/yuler/airvoice",
				Releases: []model.Release{
					{TagName: "v0.6.22", URL: "https://github.com/yuler/airvoice/releases/tag/v0.6.22"},
					{TagName: "v0.6.21", URL: "https://github.com/yuler/airvoice/releases/tag/v0.6.21"},
					{TagName: "v0.6.16", URL: "https://github.com/yuler/airvoice/releases/tag/v0.6.16"},
				},
			},
			{
				NameWithOwner: "yuler/solo",
				URL:           "https://github.com/yuler/solo",
				Releases: []model.Release{
					{TagName: "v1.0.0", Name: "First", URL: "https://github.com/yuler/solo/releases/tag/v1.0.0"},
				},
			},
		},
	}
	recap.ComputeSummary()

	var buf bytes.Buffer
	if err := Markdown(&buf, recap, Options{}); err != nil {
		t.Fatalf("Markdown failed: %v", err)
	}
	out := buf.String()
	wantAgg := "- **3** releases ([v0.6.16](https://github.com/yuler/airvoice/releases/tag/v0.6.16) … [v0.6.22](https://github.com/yuler/airvoice/releases/tag/v0.6.22))\n"
	if !strings.Contains(out, wantAgg) {
		t.Errorf("missing aggregated releases line %q:\n%s", wantAgg, out)
	}
	if strings.Contains(out, "- [v0.6.21]") {
		t.Fatalf("aggregated section should not list middle tags:\n%s", out)
	}
	wantOne := "- [v1.0.0 — First](https://github.com/yuler/solo/releases/tag/v1.0.0)\n"
	if !strings.Contains(out, wantOne) {
		t.Errorf("single release should stay as one link %q:\n%s", wantOne, out)
	}
}

func TestMarkdownOmitsEmptyURLs(t *testing.T) {
	recap := &model.Recap{
		User: "yuler",
		Repos: []model.RepoActivity{
			{
				NameWithOwner: "yuler/▓▒░▓▒░",
				IsPrivate:     true,
				PullRequests: []model.PullRequest{
					{Number: 12, Title: "feat: ▓▒░▓▒", State: "MERGED", Additions: 10, Deletions: 2, ChangedFiles: 1, CommitCount: 1},
				},
				Reviews: []model.ReviewActivity{
					{PRNumber: 9, PRTitle: "fix: ▒░▓▒", PRAuthor: "▓▒░▓▒", State: "APPROVED"},
				},
				Issues: []model.Issue{
					{Number: 3, Title: "▓▒░▓▒", State: "OPEN"},
				},
				Releases: []model.Release{
					{TagName: "v1.0.0", Name: "▓▒░▓▒"},
				},
			},
		},
	}
	recap.ComputeSummary()

	var buf bytes.Buffer
	if err := Markdown(&buf, recap, Options{}); err != nil {
		t.Fatalf("Markdown failed: %v", err)
	}
	out := buf.String()
	if strings.Contains(out, "](") {
		t.Fatalf("expected no markdown links when URLs are empty:\n%s", out)
	}
	for _, want := range []string{
		"## yuler/▓▒░▓▒░ `private`",
		"- **#12** `MERGED` **feat: ▓▒░▓▒**",
		"- `APPROVED` #9 fix: ▒░▓▒ · @▓▒░▓▒",
		"- `OPEN` #3 ▓▒░▓▒",
		"- v1.0.0 — ▓▒░▓▒",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q:\n%s", want, out)
		}
	}
}

func TestMarkdownWarningsFooter(t *testing.T) {
	recap := &model.Recap{
		User:     "yuler",
		Warnings: []string{"cap:merged_prs: reached 500-result limit; some merged PRs may be missing"},
	}
	recap.ComputeSummary()

	var buf bytes.Buffer
	if err := Markdown(&buf, recap, Options{}); err != nil {
		t.Fatalf("Markdown failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"> warnings:\n",
		"> - cap:merged_prs: reached 500-result limit; some merged PRs may be missing\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q:\n%s", want, out)
		}
	}
}

func TestPrettyFallsBackWithoutColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("GH_FORCE_TTY", "")
	recap := &model.Recap{User: "yuler"}
	recap.ComputeSummary()

	var buf bytes.Buffer
	if err := Pretty(&buf, recap, Options{}); err != nil {
		t.Fatalf("Pretty failed: %v", err)
	}
	if !strings.Contains(buf.String(), "# GitHub Recap — @yuler") {
		t.Fatalf("expected plain markdown, got %q", buf.String())
	}
}

func TestPrettyRendersANSIWhenColorForced(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("GH_FORCE_TTY", "80")
	recap := &model.Recap{
		User: "yuler",
		Repos: []model.RepoActivity{{
			NameWithOwner: "yuler/gh-recap",
			URL:           "https://github.com/yuler/gh-recap",
			PullRequests: []model.PullRequest{{
				Number: 1, Title: "Init", State: "MERGED",
				URL: "https://github.com/yuler/gh-recap/pull/1",
			}},
		}},
	}
	recap.ComputeSummary()

	var buf bytes.Buffer
	if err := Pretty(&buf, recap, Options{}); err != nil {
		t.Fatalf("Pretty failed: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("expected ANSI color codes in pretty output, got %q", out)
	}
	if strings.Contains(out, "# GitHub Recap") {
		t.Fatalf("expected glamour-rendered output, still looks like raw markdown: %q", out)
	}

	var fullBuf bytes.Buffer
	if err := Pretty(&fullBuf, sampleRecap(), Options{Full: true}); err != nil {
		t.Fatalf("Pretty full failed: %v", err)
	}
	fullOut := fullBuf.String()
	if strings.Contains(fullOut, "{{{1") || strings.Contains(fullOut, "}}}1") || strings.Contains(fullOut, "foldmethod=marker") {
		t.Fatalf("expected glamour to strip HTML fold comments, got: %q", fullOut)
	}
}
