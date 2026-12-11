package deps

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RequireAuth checks that GitHub credentials are available via GH_TOKEN /
// GITHUB_TOKEN or an authenticated GitHub CLI (`gh`). Call it before any
// network fetch.
func RequireAuth() error {
	if strings.TrimSpace(os.Getenv("GH_TOKEN")) != "" || strings.TrimSpace(os.Getenv("GITHUB_TOKEN")) != "" {
		return nil
	}
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("gh is not in PATH and neither GH_TOKEN nor GITHUB_TOKEN is set; install the GitHub CLI from https://cli.github.com or export GH_TOKEN")
	}
	out, err := exec.Command("gh", "auth", "status").CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		if len(msg) > 400 {
			msg = msg[:400]
		}
		return fmt.Errorf("gh is not authenticated; run `gh auth login` or export GH_TOKEN\n%s", msg)
	}
	return nil
}
