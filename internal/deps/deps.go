package deps

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// RequireGH checks that the GitHub CLI is installed and authenticated.
// Call it before any network fetch.
func RequireGH() error {
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("gh is not in PATH; install the GitHub CLI from https://cli.github.com")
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
		return fmt.Errorf("gh is not authenticated; run `gh auth login`\n%s", msg)
	}
	return nil
}
