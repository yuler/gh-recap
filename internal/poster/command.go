package poster

import (
	"path/filepath"
	"strconv"
	"strings"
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
}

// Command rebuilds `gh recap ... --poster` from the flags that were passed.
func Command(c CommandFlags) string {
	parts := []string{"gh recap"}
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
	opt("--org", c.Org)
	opt("--repo", c.Repo)
	if c.Public {
		parts = append(parts, "--public")
	}
	return strings.Join(append(parts, "--poster"), " ")
}

// InputCommand is the command line for a poster rendered from --poster-input.
func InputCommand(path string) string {
	if path != "-" {
		path = filepath.Base(path)
	}
	return "gh recap --poster-input " + quote(path)
}

func quote(s string) string {
	if strings.ContainsAny(s, " \t'\"$`\\") {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}
	return s
}
