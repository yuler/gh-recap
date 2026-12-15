// Package redact masks sensitive fields on private repositories while keeping
// public repositories and aggregate activity counts intact.
package redact

import (
	"hash/fnv"
	"regexp"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/yuler/gh-recap/internal/model"
)

// MaskChars are the deterministic block characters used for redacted text.
// Poster SVG rendering recognizes runs of these runes and draws mosaic tiles.
var maskChars = []rune{'▓', '▒', '░'}

// IsMaskRune reports whether r is one of the redaction block characters.
func IsMaskRune(r rune) bool {
	return r == '▓' || r == '▒' || r == '░'
}

// conventionalRe matches a leading conventional-commit type (with optional scope
// and breaking-change "!") followed by ":". The scope is intentionally dropped
// when redacting so internal module names do not leak.
var conventionalRe = regexp.MustCompile(`^(?i)(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([^)]*\))?(!?):\s*(.*)$`)

// MaskPrivate redacts sensitive text on every private repository in r in place.
// Public repositories, counters, diff stats, PR/issue numbers, SHAs, and release
// version tags remain untouched.
func MaskPrivate(r *model.Recap) {
	if r == nil {
		return
	}
	for i := range r.Repos {
		repo := &r.Repos[i]
		if !repo.IsPrivate {
			continue
		}
		repo.NameWithOwner = RepoName(repo.NameWithOwner, r.User)
		repo.URL = ""

		for j := range repo.PullRequests {
			pr := &repo.PullRequests[j]
			pr.Title = MaskTitle(pr.Title)
			pr.URL = ""
			pr.Body = ""
			pr.Files = nil
			for k := range pr.Commits {
				cm := &pr.Commits[k]
				cm.Message = MaskTitle(cm.Message)
				cm.URL = ""
				cm.Files = nil
			}
		}

		for j := range repo.DirectCommits {
			cm := &repo.DirectCommits[j]
			cm.Message = MaskTitle(cm.Message)
			cm.URL = ""
			cm.Files = nil
		}

		for j := range repo.Reviews {
			rev := &repo.Reviews[j]
			rev.PRTitle = MaskTitle(rev.PRTitle)
			rev.PRURL = ""
			if rev.PRAuthor != "" && !strings.EqualFold(rev.PRAuthor, r.User) {
				rev.PRAuthor = MaskKeepFirst(rev.PRAuthor)
			}
		}

		for j := range repo.Issues {
			iss := &repo.Issues[j]
			iss.Title = MaskTitle(iss.Title)
			iss.URL = ""
		}

		for j := range repo.Releases {
			rel := &repo.Releases[j]
			if rel.Name != "" && rel.Name != rel.TagName {
				rel.Name = MaskTitle(rel.Name)
			}
			rel.URL = ""
		}
	}
}

// Owner masks a GitHub org/owner name unless it matches selfUser.
func Owner(owner, selfUser string) string {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return ""
	}
	if selfUser != "" && strings.EqualFold(owner, strings.TrimSpace(selfUser)) {
		return owner
	}
	return MaskKeepFirst(owner)
}

// RepoName masks a repository name ("owner/repo" or "repo").
// When owner matches selfUser, owner stays readable and only the repo name is masked.
func RepoName(nameWithOwner, selfUser string) string {
	s := strings.TrimSpace(nameWithOwner)
	if s == "" {
		return ""
	}
	owner, repo, hasSlash := strings.Cut(s, "/")
	if !hasSlash {
		return MaskKeepFirst(s)
	}
	return Owner(owner, selfUser) + "/" + MaskKeepFirst(repo)
}

// MaskKeepFirst keeps the first rune of s (when len >= 2) and replaces the
// remainder with deterministic mask characters. Single-rune names are masked
// completely so they do not leak.
func MaskKeepFirst(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	if len(runes) == 1 {
		return maskCells(2, s)
	}
	rest := string(runes[1:])
	w := runewidth.StringWidth(rest)
	if w < 2 {
		w = 2
	}
	if w > 14 {
		w = 14
	}
	return string(runes[0]) + maskCells(w, s)
}

// MaskTitle preserves a leading emoji and/or conventional-commit type prefix
// (dropping any parenthesized scope) and masks the remaining words.
func MaskTitle(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Only keep the first line (matches poster/markdown subject semantics).
	if line, _, ok := strings.Cut(s, "\n"); ok {
		s = strings.TrimSpace(line)
	}

	var prefixParts []string
	rest := s

	if em, after, ok := splitLeadingEmoji(rest); ok {
		prefixParts = append(prefixParts, em)
		rest = strings.TrimSpace(after)
	}

	if m := conventionalRe.FindStringSubmatch(rest); m != nil {
		kind := strings.ToLower(m[1]) + m[3] + ":"
		prefixParts = append(prefixParts, kind)
		rest = strings.TrimSpace(m[4])
	}

	masked := maskWords(rest)
	if masked == "" {
		masked = maskCells(4, s)
	}
	if len(prefixParts) == 0 {
		return masked
	}
	return strings.Join(prefixParts, " ") + " " + masked
}

func maskWords(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	out := make([]string, 0, len(fields))
	for i, w := range fields {
		cells := runewidth.StringWidth(w)
		if cells < 2 {
			cells = 2
		}
		if cells > 12 {
			cells = 12
		}
		out = append(out, maskCells(cells, w+"#"+string(rune('0'+i%10))))
	}
	return strings.Join(out, " ")
}

// maskCells returns a deterministic sequence of n block runes (▓▒░) seeded by key,
// avoiding 3 identical runes in a row so the texture looks organically mottled.
func maskCells(n int, key string) string {
	if n <= 0 {
		return ""
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	state := h.Sum64()

	out := make([]rune, n)
	for i := 0; i < n; i++ {
		// xorshift64* step
		state ^= state >> 12
		state ^= state << 25
		state ^= state >> 27
		idx := int((state * 2685821657736338717) % 3)
		ch := maskChars[idx]
		if i >= 2 && out[i-1] == ch && out[i-2] == ch {
			ch = maskChars[(idx+1)%3]
		}
		out[i] = ch
	}
	return string(out)
}

// splitLeadingEmoji extracts a leading emoji grapheme (e.g. "✨", "🐛", "🛠️")
// if present at the start of s.
func splitLeadingEmoji(s string) (emoji, rest string, ok bool) {
	runes := []rune(s)
	if len(runes) == 0 || !isEmojiStart(runes[0]) {
		return "", s, false
	}
	end := 1
	for end < len(runes) {
		r := runes[end]
		if r == 0xFE0F || r == 0xFE0E || r == 0x200D || (r >= 0x1F3FB && r <= 0x1F3FF) {
			end++
			if r == 0x200D && end < len(runes) {
				end++
			}
			continue
		}
		break
	}
	return string(runes[:end]), string(runes[end:]), true
}

func isEmojiStart(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) || unicode.IsPunct(r) {
		return false
	}
	return (r >= 0x2600 && r <= 0x27BF) ||
		(r >= 0x1F300 && r <= 0x1FAFF) ||
		(r >= 0x2300 && r <= 0x23FF)
}
