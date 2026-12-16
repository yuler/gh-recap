# gh-recap

**English** | [中文](README.zh.md)

A standalone CLI (`gh-recap`) and `gh` CLI extension (`gh recap`) that collects, deduplicates, and structures your daily GitHub activities across all personal and org repositories (public and private by default) into clean Markdown, JSON, or shareable SVG/PNG posters — built for high-velocity AI-assisted coding workflows.

## Screenshots

The three poster styles, each in light and dark themes (rendered from sample data):

| Style    | Light                                       | Dark                                      |
| -------- | ------------------------------------------- | ----------------------------------------- |
| receipt  | ![receipt light](shots/receipt-light.png)   | ![receipt dark](shots/receipt-dark.png)   |
| code     | ![code light](shots/code-light.png)         | ![code dark](shots/code-dark.png)         |
| terminal | ![terminal light](shots/terminal-light.png) | ![terminal dark](shots/terminal-dark.png) |

## Motivation

When AI agents write code, open PRs, review, and ship 50–100 commits a day, it's easy to lose track of what actually happened. `gh-recap` focuses strictly on **fast, deterministic data collection and aggregation** (grouping noisy commits under their PRs and repos), so you can skim it directly, feed it into an AI Agent (via the companion Skill), or export a crisp poster image to share.

## Installation

### Standalone CLI (recommended for shell completion & compressed upgrades)

```bash
curl -fsSL https://raw.githubusercontent.com/yuler/gh-recap/main/install.sh | sh
```

Upgrade anytime with:

```bash
gh-recap upgrade
```

### GitHub CLI Extension

```bash
gh extension install yuler/gh-recap
```

Every `gh-recap ...` command below also works identically as `gh recap ...`.

`gh-recap` checks dependencies before it fetches or renders:

- Either `GH_TOKEN` / `GITHUB_TOKEN` in your environment, or an authenticated [GitHub CLI](https://cli.github.com) (`gh auth login`)
- A PNG renderer when the poster format is PNG: `resvg`, `rsvg-convert`, `inkscape`, or `magick`

Markdown, JSON, and SVG posters do not need a renderer. `config`, `skill`, `completion`, `version`, and `upgrade` do not need `gh`.

## AI Agent Skill

`gh-recap` ships with a companion [Agent Skill](./skills/gh-recap/SKILL.md) installed directly via Go (no Node.js / `npx` required) across agent environments (`~/.agents/skills/gh-recap`, `~/.gemini/config/skills/gh-recap`, `~/.claude/skills/gh-recap`):

```bash
gh-recap skill install
# Optionally pin a branch, tag, or commit:
gh-recap skill install --ref main
# Check status or uninstall:
gh-recap skill status
gh-recap skill uninstall
```

Once installed, ask your agent in natural language:

- *"Recap what I shipped on GitHub today"*
- *"帮我总结一下昨天在 GitHub 上做了什么"*
- *"Summarize my GitHub PRs from the last 7 days and generate a dark terminal-style poster"*

## Usage

```bash
# Today's activities (system timezone 00:00 → now), Markdown to stdout
gh-recap

# Yesterday's activities (for next-morning catch-up)
gh-recap --yesterday

# Specific date or window
gh-recap --date 2026-12-08
gh-recap --days 7
gh-recap --since 2026-12-01 --until 2026-12-07

# Filtering & formatting
gh-recap --json
gh-recap --include-files
gh-recap --public
gh-recap --mask-private
gh-recap --org my-org --repo owner/name --user octocat
```

`--public` reads public repositories only. `--mask-private` keeps private repositories in the recap with their names, titles, and URLs redacted (rendered as pixel-mosaic tiles on posters) while preserving counts and diff stats. The default reads public and private repositories in full.

### Shell Completion

```bash
gh-recap completion bash --help
gh-recap completion zsh --help
gh-recap completion fish --help
gh-recap completion powershell --help
```

## What is collected (and what is not)

`gh-recap` is intentionally incomplete in a few places so Agents and humans can trust the output:

| Source | Scope in v1 |
| ------ | ----------- |
| Merged PRs | `author:@me` **and** `merged:` in the window — PRs you merge as a maintainer but did not author are out of scope (unless they also appear via your reviews / updates) |
| Authored PRs | From the contribution graph; open PRs can enter via `createdAt` **or** `updatedAt` in the window (including non-human update noise) |
| Reviews | Reviews you submitted in the window |
| Issues | **Created** in the window only — not comments, closes, or assignments |
| Direct commits | Author commits on repos already discovered, minus SHAs already under captured PRs |
| Releases | Only for repos already discovered via commits / PRs / reviews / issues; author is **not** filtered to `@me`, and bot-authored releases (e.g. `github-actions[bot]`) are included by default. Use `--ignore-bot-releases` to exclude them. A release-only day with no other activity on that repo can miss it |

### Hard caps

Collection stops at fixed limits. When a limit is hit, a stable `cap:<name>: …` string is appended to `warnings` (also printed on stderr and, for Markdown, a short `> warnings:` footer):

- Contribution buckets: up to **100** repositories each (`maxRepositories: 100`)
- Per-repo PR / review / issue contributions: **100** nodes (`contributions(first: 100)`)
- PR nested commits / files: first **100**
- Merged-PR search: **50 × 10** pages (≤ **500** results)
- Direct commits: ≤ **1000** / repo (`100 × 10` pages)
- Releases: ≤ **500** / repo (`100 × 5` pages)

## Configuration

Defaults live in `$GH_RECAP_CONFIG`, `$XDG_CONFIG_HOME/gh-recap/config.yaml`, or `~/.config/gh-recap/config.yaml`. Command-line flags override the file.

```bash
gh-recap config init
gh-recap config init --config ~/dotfiles/gh-recap.yaml
gh-recap config init --overwrite
gh-recap config path
```

`config init` writes a commented YAML file with the current defaults (styles `code,receipt,terminal`, themes `light,dark`, `outdir`, `public`, and the rest). It writes the system IANA timezone into `timezone` (empty in a hand-written file means the system zone). It refuses to replace an existing file unless you pass `--overwrite`.

## Poster Mode (`gh-recap poster`)

Generate a shareable SVG or Retina PNG poster from your GitHub activity, or from saved `gh-recap --json` output.

```bash
# Today's activity as a receipt poster (default style: receipt, theme: light)
gh-recap poster

# Pick a style and theme; the format is inferred from the --out extension
gh-recap poster --yesterday --style terminal --theme dark --out recap.png
gh-recap poster --days 7 --style code --out weekly.svg

# A directory gets the dated filename inside it: tmp/gh-recap-<date>.png
gh-recap poster --yesterday --out tmp

# One fetch, every style and theme. A directory receives one file per combination.
# The receipt and light defaults are included too, so the files stay distinct:
# tmp/gh-recap-<date>-receipt-light.png, ...-code-dark.png, and so on.
# A single poster (no extra style or theme) stays gh-recap-<date>.png.
gh-recap poster --yesterday --style all --theme all --out tmp

# Busy day: show at most 4 items per repo and 6 repos, folding the rest into "+N more"
gh-recap poster --yesterday --short

# Shareable poster with private repositories redacted as mosaic tiles
gh-recap poster --yesterday --mask-private --out recap.png

# Custom heading text
gh-recap poster --title "Weekly Ship Log"

# Render from saved or piped JSON
gh-recap --json > recap.json && gh-recap poster --input recap.json --out recap.png
gh-recap --json | gh-recap poster --input - --out recap.png
```

| Flag       | Values                                            | Default               |
| ---------- | ------------------------------------------------- | --------------------- |
| `--style`  | `code`, `receipt`, `terminal`, `all` (repeatable) | `receipt`             |
| `--theme`  | `light`, `dark`, `all` (repeatable)               | `light`               |
| `--out`    | `*.svg`, `*.png`, directory, or `-`               | `gh-recap-<date>.png` |
| `--format` | `svg`, `png`                                      | from `--out`, or png  |
| `--input`  | gh-recap JSON file, or `-`                        | collect live activity |
| `--title`  | any text                                          | the style's heading   |
| `--short`  | flag                                              | off (list everything) |

Styles:

- `receipt`: a 720px thermal receipt with torn edges, diff totals, and a barcode.
- `code`: a 1200px TypeScript snippet in an editor window.
- `terminal`: a 1200px terminal window showing the `gh-recap` output as a tree.

Posters use the system monospace fonts (`JetBrains Mono`, `SF Mono`, `Menlo`, `Consolas`) and system emoji fonts.

> **Note on PNG export:** SVG is generated in pure Go with zero runtime dependencies. Exporting `.png` uses the first available local renderer in `PATH` (`resvg`, `rsvg-convert`, `inkscape`, or `magick`). Those renderers paint color-emoji fonts as blank or black glyphs, so when Noto Color Emoji is installed its color bitmaps are embedded in the SVG before rasterizing.

## JSON for Agents

`gh recap --json` includes `"schema_version": 1` and optional `warnings` (including `cap:` truncation signals). Field notes: [docs/json.md](./docs/json.md).

## Design

See [DESIGN.md](./DESIGN.md) for the full architecture and specification.

[中文说明](README.zh.md)
