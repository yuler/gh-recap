package poster

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yuler/gh-recap/internal/redact"
)

// CommandFlags are the window and filter flags echoed in the command line shown by
// the code and terminal styles.
type CommandFlags struct {
	Yesterday    bool
	Date         string
	Days         int
	Since, Until string
	User         string // omitted when empty or the default "@me"
	Org, Repo    string
	Public       bool
	MaskPrivate  bool
	ResolvedUser string // resolved GitHub login for preserving self owner when masking
}

// Command rebuilds `gh-recap poster ...` from the flags that were passed.
func Command(c CommandFlags) string {
	parts := []string{"gh-recap poster"}
	if c.Yesterday {
		parts = append(parts, "--yesterday")
	}
	opt := func(name, v string) {
		if v != "" {
			parts = append(parts, name+" "+quote(v))
		}
	}
	opt("--date", c.Date)
	if c.Days > 0 {
		parts = append(parts, "--days "+strconv.Itoa(c.Days))
	}
	opt("--since", c.Since)
	opt("--until", c.Until)
	if c.User != "@me" {
		opt("--user", c.User)
	}
	org, repo := c.Org, c.Repo
	if c.MaskPrivate {
		selfUser := c.ResolvedUser
		if selfUser == "" && c.User != "@me" {
			selfUser = c.User
		}
		if org != "" {
			org = redact.Owner(org, selfUser)
		}
		if repo != "" {
			repo = redact.RepoName(repo, selfUser)
		}
	}
	opt("--org", org)
	opt("--repo", repo)
	if c.Public {
		parts = append(parts, "--public")
	}
	if c.MaskPrivate {
		parts = append(parts, "--mask-private")
	}
	return strings.Join(parts, " ")
}

// InputCommand is the command line for a poster rendered from `poster --input`.
func InputCommand(path string) string {
	if path != "-" {
		path = filepath.Base(path)
	}
	return "gh-recap poster --input " + quote(path)
}

func quote(s string) string {
	if strings.ContainsAny(s, " \t'\"$`\\") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}
