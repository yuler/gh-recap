package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// EnvConfigPath overrides the default config location.
const EnvConfigPath = "GH_RECAP_CONFIG"

// File is the on-disk gh-recap configuration. Zero values match the CLI defaults.
type File struct {
	Public            bool   `yaml:"public"`
	MaskPrivate       bool   `yaml:"mask_private"`
	User              string `yaml:"user"`
	Org               string `yaml:"org"`
	Repo              string `yaml:"repo"`
	Full              bool   `yaml:"full"`
	IncludeFiles      bool   `yaml:"include_files"`
	IgnoreBotReleases bool   `yaml:"ignore_bot_releases"`
	// Timezone is an IANA name. Empty means the system timezone.
	Timezone string `yaml:"timezone"`
	Poster   Poster `yaml:"poster"`
}

// Poster holds poster defaults. Style and theme are comma-separated, like the flags.
type Poster struct {
	Style  string `yaml:"style"`
	Theme  string `yaml:"theme"`
	OutDir string `yaml:"outdir"`
	Format string `yaml:"format"`
	Title  string `yaml:"title"`
	Short  bool   `yaml:"short"`
}

// DefaultYAML is the commented template written by `gh-recap config init`.
// Comments stay in English and name the current flags.
const DefaultYAML = `# gh-recap configuration
# Docs: https://github.com/yuler/gh-recap
#
# Flags on the command line override these values.
# Rewrite this file with: gh-recap config init --overwrite

# Only public repositories. false (default) reads public and private.
public: false

# Mask private repository names and titles instead of hiding them.
# Cannot be combined with public: true.
mask_private: false

# GitHub username. "@me" is the authenticated user.
user: "@me"

# Limit to one organization or owner. Empty means every owner.
org: ""

# Limit to one repository (name or owner/name). Empty means every repository.
repo: ""

# Include PR bodies and commit lists. false keeps the short summary.
full: false

# Include changed file paths on pull requests. true implies full.
include_files: false

# Exclude bot-authored releases (e.g. github-actions[bot]). false includes them.
ignore_bot_releases: false

# IANA timezone for the activity window (today, yesterday, --date, --days).
# Empty uses the system timezone. config-init writes the detected system zone.
timezone: ""

poster:
  # Comma-separated styles: code, receipt, terminal, or all.
  style: receipt

  # Comma-separated themes: light, dark, or all.
  theme: light

  # Output directory or file (.svg, .png, a directory, or "-" for stdout).
  # Empty writes gh-recap-<date>.png in the working directory. Maps to poster --out.
  outdir: ""

  # svg or png. Empty infers the format from outdir, otherwise png.
  format: png

  # Poster heading. Empty keeps the style's own heading.
  title: ""

  # true limits the poster to 4 items per repo and 6 repos.
  short: false
`

// DefaultPath is $GH_RECAP_CONFIG, otherwise $XDG_CONFIG_HOME/gh-recap/config.yaml,
// otherwise ~/.config/gh-recap/config.yaml.
func DefaultPath() (string, error) {
	if p := strings.TrimSpace(os.Getenv(EnvConfigPath)); p != "" {
		return expandHome(p)
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "gh-recap", "config.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gh-recap", "config.yaml"), nil
}

// ResolvePath expands explicitPath when set; otherwise returns DefaultPath.
func ResolvePath(explicitPath string) (string, error) {
	path := strings.TrimSpace(explicitPath)
	if path == "" {
		return DefaultPath()
	}
	return expandHome(path)
}

// Load reads the config file. A missing default path returns a zero File.
// An explicit path that does not exist is an error.
func Load(explicitPath string) (File, error) {
	path, err := ResolvePath(explicitPath)
	if err != nil {
		return File{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && strings.TrimSpace(explicitPath) == "" {
			return File{}, nil
		}
		return File{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return File{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	return f, nil
}

// Init writes the commented default config to path.
// overwrite replaces an existing file; otherwise an existing file is left untouched.
func Init(explicitPath string, overwrite bool) (string, bool, error) {
	path, err := ResolvePath(explicitPath)
	if err != nil {
		return "", false, err
	}
	replaced := false
	if _, err := os.Stat(path); err == nil {
		if !overwrite {
			return "", false, fmt.Errorf("config already exists: %s (pass --overwrite to replace it)", path)
		}
		replaced = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", false, fmt.Errorf("stat config %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", false, fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(renderedDefaultYAML()), 0o600); err != nil {
		return "", false, fmt.Errorf("write config %s: %w", path, err)
	}
	return path, replaced, nil
}

// renderedDefaultYAML fills timezone with the system zone so a fresh config
// records the clock the window will use.
func renderedDefaultYAML() string {
	return strings.Replace(DefaultYAML, `timezone: ""`, "timezone: "+strconv.Quote(SystemTimezone()), 1)
}

// LoadLocation resolves name to a time zone. An empty name or "local" uses the system zone.
func LoadLocation(name string) (*time.Location, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.EqualFold(name, "local") {
		name = SystemTimezone()
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, "", fmt.Errorf("invalid timezone %q: %w", name, err)
	}
	return loc, loc.String(), nil
}

// SystemTimezone is the IANA name of the machine clock. Go's time.Local reports
// "Local", which is not a name GitHub or the config file can store.
func SystemTimezone() string {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" && !strings.EqualFold(tz, "local") {
		if _, err := time.LoadLocation(tz); err == nil {
			return tz
		}
	}
	for _, p := range localtimePaths() {
		if name := zoneFromPath(p); name != "" {
			return name
		}
	}
	if name := time.Local.String(); name != "" && name != "Local" {
		return name
	}
	return "UTC"
}

func localtimePaths() []string {
	var out []string
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		out = append(out, target)
	}
	if resolved, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		out = append(out, resolved)
	}
	return out
}

func zoneFromPath(p string) string {
	const marker = "zoneinfo/"
	i := strings.LastIndex(p, marker)
	if i < 0 {
		return ""
	}
	name := p[i+len(marker):]
	if _, err := time.LoadLocation(name); err != nil {
		return ""
	}
	return name
}

func expandHome(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if p == "~" {
			return home, nil
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}
