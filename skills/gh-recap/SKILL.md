---
name: gh-recap
description: Summarize daily or recent GitHub coding activity (PRs, commits, reviews, issues, releases) using the `gh recap` CLI extension. Use when the user asks to recap what they did today, yesterday, or this week across their GitHub repositories.
---

# gh-recap

Use the `gh recap` GitHub CLI extension to collect structured GitHub activity and synthesize a concise, high-signal summary for the user.

## Prerequisite Check

Before running `gh recap`, check dependencies. The CLI does this itself and stops before fetching when one is missing:

1. `gh` is installed and authenticated: `gh auth status`
2. For a PNG poster, one of `resvg`, `rsvg-convert`, `inkscape`, or `magick` is on `PATH`. SVG output does not need a renderer.

Verify the extension is installed:

```bash
gh extension list | grep gh-recap
```

If missing, ask the user to install it (or install from local repo):

```bash
gh extension install yuler/gh-recap
```

## Collecting Activity

Pick the flag that matches the user's requested timeframe:

- Today (default): `gh recap`
- Yesterday (morning catch-up): `gh recap --yesterday`
- Specific date: `gh recap --date YYYY-MM-DD`
- Multi-day / weekly: `gh recap --days 7`
- Custom range: `gh recap --since YYYY-MM-DD --until YYYY-MM-DD`
- Filtered by org/repo: add `--org <org>` or `--repo <owner/repo>`
- Public repositories only (default reads public and private): add `--public`
- Need changed file paths for deeper context: add `--include-files`
- Need exact machine-readable structure: add `--json`
- Generate a shareable poster image (SVG/PNG): add `--poster --poster-style <receipt|code|terminal> --poster-theme <light|dark> --outdir <file-or-directory>` (both style and theme accept a comma-separated list or repeated flags; one fetch writes every combination; a directory receives `gh-recap-<date>.png`, or `gh-recap-<date>-<style>-<theme>.png` when more than one poster is produced — the receipt and light defaults are part of that name too; add `--poster-short` on busy days)
- Render a poster from saved JSON: `gh recap --json > recap.json`, then `gh recap --poster-input recap.json --outdir <path>` (only gh-recap JSON is accepted)

## Summarization Rules

1. **Group by outcome, not raw commit noise**: High-velocity AI coding creates dozens of commits per PR. Synthesize each PR and related direct commits into 1–2 crisp bullet points describing *what shipped or changed* and *why it matters*.
2. **Organize by repository**: Order repositories by impact (merged PRs & releases first).
3. **Highlight key signals**:
   - **Shipped / Merged** (PRs merged, Releases published)
   - **In Progress** (Open PRs, direct commits)
   - **Collaboration** (PR reviews, Issues opened)
4. **Stay concise & reply in chat**: Present the summary directly in the conversation (matching the user's language, e.g. Chinese). Do **not** write files to disk unless the user explicitly asks to save the recap.
5. **Handle empty windows cleanly**: If no activity is found, state that briefly and suggest checking `--yesterday` or `--days 7`.
