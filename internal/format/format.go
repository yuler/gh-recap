package format

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	ghmarkdown "github.com/cli/go-gh/v2/pkg/markdown"
	"github.com/cli/go-gh/v2/pkg/term"
	"github.com/yuler/gh-recap/internal/model"
)

// Options controls Markdown rendering detail.
type Options struct {
	// Full includes PR bodies, commit lists, and file lists when present.
	Full bool
}

// JSON writes the Recap as indented JSON.
func JSON(w io.Writer, r *model.Recap) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}

// Markdown writes the Recap as clean, AI- and human-friendly Markdown.
func Markdown(w io.Writer, r *model.Recap, opts Options) error {
	_, err := io.WriteString(w, buildMarkdown(r, opts))
	return err
}

// Pretty writes Markdown to w. When stdout is a color-capable TTY it renders
// with glamour (layout + colors); otherwise it writes plain Markdown.
func Pretty(w io.Writer, r *model.Recap, opts Options) error {
	md := buildMarkdown(r, opts)
	t := term.FromEnv()
	if !t.IsColorEnabled() {
		_, err := io.WriteString(w, md)
		return err
	}

	width := 80
	if tw, _, err := t.Size(); err == nil && tw > 0 {
		width = tw
	}

	out, err := ghmarkdown.Render(md,
		ghmarkdown.WithTheme(t.Theme()),
		ghmarkdown.WithWrap(width),
		ghmarkdown.WithoutIndentation(),
	)
	if err != nil {
		// Fall back to plain Markdown rather than failing the whole recap.
		_, werr := io.WriteString(w, md)
		if werr != nil {
			return werr
		}
		return nil
	}
	_, err = io.WriteString(w, out)
	return err
}

func buildMarkdown(r *model.Recap, opts Options) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# GitHub Recap — @%s\n\n", r.User)
	fmt.Fprintf(&b, "- **Window:** `%s` → `%s` (%s)\n",
		r.From.Format("2006-01-02 15:04"),
		r.To.Format("2006-01-02 15:04"),
		r.Timezone,
	)

	s := r.Summary
	fmt.Fprintf(&b, "- **Summary:** active repos %d · PRs %d · merged %d · reviews %d · commits %d · issues %d · releases %d\n\n",
		s.ActiveRepos, s.PRsAuthored, s.PRsMerged, s.PRsReviewed, s.PRCommits+s.DirectCommits, s.Issues, s.Releases,
	)

	if len(r.Repos) == 0 {
		b.WriteString("_No GitHub activity found in this time range._\n")
		writeWarningsFooter(&b, r.Warnings)
		return b.String()
	}

	hasFoldedPR := false
	for _, repo := range r.Repos {
		vis := ""
		if repo.IsPrivate {
			vis = " `private`"
		}
		fmt.Fprintf(&b, "## %s%s\n\n", mdLink(repo.NameWithOwner, repo.URL), vis)

		if len(repo.PullRequests) > 0 {
			b.WriteString("### Pull Requests\n\n")
			for _, pr := range repo.PullRequests {
				if writePR(&b, pr, opts.Full) {
					hasFoldedPR = true
				}
			}
			b.WriteString("\n")
		}

		if len(repo.DirectCommits) > 0 {
			b.WriteString("### Direct Commits\n\n")
			for _, cm := range repo.DirectCommits {
				fmt.Fprintf(&b, "- `%s` %s\n", cm.ShortSHA(), cm.Message)
			}
			b.WriteString("\n")
		}

		if len(repo.Reviews) > 0 {
			b.WriteString("### Reviews\n\n")
			for _, rev := range repo.Reviews {
				author := ""
				if rev.PRAuthor != "" {
					author = fmt.Sprintf(" · @%s", rev.PRAuthor)
				}
				fmt.Fprintf(&b, "- `%s` %s %s%s\n", rev.State, mdLink(fmt.Sprintf("#%d", rev.PRNumber), rev.PRURL), rev.PRTitle, author)
			}
			b.WriteString("\n")
		}

		if len(repo.Issues) > 0 {
			b.WriteString("### Issues\n\n")
			for _, iss := range repo.Issues {
				fmt.Fprintf(&b, "- `%s` %s %s\n", iss.State, mdLink(fmt.Sprintf("#%d", iss.Number), iss.URL), iss.Title)
			}
			b.WriteString("\n")
		}

		if n := len(repo.Releases); n > 0 {
			b.WriteString("### Releases\n\n")
			b.WriteString(formatReleases(repo.Releases))
			b.WriteString("\n")
		}
	}

	if hasFoldedPR {
		// nolinebreak avoids a Neovim foldtext+wrap+conceal bug that inserts
		// phantom padding spaces mid-line on folded Markdown links.
		b.WriteString("<!-- vim: set foldmethod=marker foldlevel=0 nolinebreak: -->\n")
	}

	writeWarningsFooter(&b, r.Warnings)
	return b.String()
}

// formatReleases collapses a repo's releases into one Markdown bullet.
// Releases are expected newest-first (collector sort). A single release keeps
// the old one-line link; multiple become "N releases (oldest … newest)".
func formatReleases(rels []model.Release) string {
	if len(rels) == 0 {
		return ""
	}
	if len(rels) == 1 {
		rel := rels[0]
		label := rel.TagName
		if rel.Name != "" && rel.Name != rel.TagName {
			label = fmt.Sprintf("%s — %s", rel.TagName, rel.Name)
		}
		return fmt.Sprintf("- %s\n", mdLink(label, rel.URL))
	}
	newest, oldest := rels[0], rels[len(rels)-1]
	return fmt.Sprintf("- **%d** releases (%s … %s)\n",
		len(rels), mdLink(oldest.TagName, oldest.URL), mdLink(newest.TagName, newest.URL))
}

func mdLink(text, url string) string {
	if url == "" {
		return text
	}
	return fmt.Sprintf("[%s](%s)", text, url)
}

func writeWarningsFooter(b *strings.Builder, warnings []string) {
	if len(warnings) == 0 {
		return
	}
	b.WriteString("\n> warnings:\n")
	for _, w := range warnings {
		fmt.Fprintf(b, "> - %s\n", w)
	}
}

// writePR formats a single Pull Request and reports whether foldable detail
// lines were written beneath it.
func writePR(b *strings.Builder, pr model.PullRequest, full bool) bool {
	commits := pr.CommitCount
	if commits == 0 {
		commits = len(pr.Commits)
	}
	commitLabel := "commits"
	if commits == 1 {
		commitLabel = "commit"
	}
	fileLabel := "files"
	if pr.ChangedFiles == 1 {
		fileLabel = "file"
	}

	var details []string
	if full {
		if pr.Body != "" {
			details = append(details, fmt.Sprintf("  - %s", pr.Body))
		}
		if len(pr.Commits) > 0 {
			label := "1 commit"
			if len(pr.Commits) != 1 {
				label = fmt.Sprintf("%d commits", len(pr.Commits))
			}
			details = append(details, fmt.Sprintf("  - %s", label))
			for _, cm := range pr.Commits {
				details = append(details, fmt.Sprintf("    - `%s` %s", cm.ShortSHA(), cm.Message))
			}
		}
		if len(pr.Files) > 0 {
			details = append(details, fmt.Sprintf("  - Files: `%s`", strings.Join(pr.Files, "`, `")))
		}
	}

	prRef := mdLink(fmt.Sprintf("#%d", pr.Number), pr.URL)
	if len(details) == 0 {
		fmt.Fprintf(b, "- **%s** `%s` **%s** · `+%d`/`-%d` · %d %s · %d %s\n",
			prRef, pr.State, pr.Title, pr.Additions, pr.Deletions, pr.ChangedFiles, fileLabel, commits, commitLabel,
		)
		return false
	}

	// Fold PR details by default in Vim/Neovim via marker folds in HTML comments.
	fmt.Fprintf(b, "- **%s** `%s` **%s** · `+%d`/`-%d` · %d %s · %d %s <!-- {{{1 -->\n",
		prRef, pr.State, pr.Title, pr.Additions, pr.Deletions, pr.ChangedFiles, fileLabel, commits, commitLabel,
	)
	for i, line := range details {
		if i == len(details)-1 {
			fmt.Fprintf(b, "%s <!-- }}}1 -->\n", line)
		} else {
			fmt.Fprintf(b, "%s\n", line)
		}
	}
	return true
}
