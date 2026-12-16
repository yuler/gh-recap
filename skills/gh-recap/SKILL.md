---
name: gh-recap
description: Summarize daily or recent GitHub coding activity (PRs, commits, reviews, issues, releases) using `gh-recap` (standalone or `gh recap` extension). Use when the user asks to recap what they did today, yesterday, or this week across their GitHub repositories.
---

# gh-recap

Use `gh-recap` (also available as the `gh recap` GitHub CLI extension) to collect structured GitHub activity and synthesize a concise, high-signal summary for the user.

## Prerequisite Check

Before running `gh-recap`, check dependencies. The CLI does this itself and stops before fetching when one is missing:

1. Either `GH_TOKEN` / `GITHUB_TOKEN` is set, or `gh` is installed and authenticated (`gh auth status`)
2. For a PNG poster, one of `resvg`, `rsvg-convert`, `inkscape`, or `magick` is on `PATH`. SVG output does not need a renderer.

Verify `gh-recap` is installed (standalone or as a `gh` extension):

```bash
command -v gh-recap || gh extension list | grep gh-recap
```

If missing, ask the user to install it:

```bash
# Standalone
curl -fsSL https://raw.githubusercontent.com/yuler/gh-recap/main/install.sh | sh
# Or as a gh extension
gh extension install yuler/gh-recap
```

## Prefer `--json` when parsing

- **Agents / pipelines:** run with `--json`. Read `schema_version` (currently `1`) and field notes in [`docs/json.md`](../../docs/json.md).
- **Humans / chat skim:** default Markdown is fine.
- Do **not** scrape Markdown for structure. Full Markdown (`--full`) may contain HTML fold comments (`<!-- {{{1 -->` / vim modeline) that are noise for parsers — prefer JSON for any programmatic use.

## Warnings and completeness

Always read `warnings` in JSON (and the same lines on stderr). Treat prefixes as:

| Prefix / shape | Meaning |
| -------------- | ------- |
| `cap:<name>: …` | A hard collection limit was hit; the universe is **incomplete** — say so if it matters to the summary |
| other strings | Soft fetch errors (e.g. one repo enrichment failed) |

Do not invent activity that is not in the payload. Scope caveats (merged PRs = authored+merged only; issues = created only; releases only on already-discovered repos, bot-authored releases included by default unless `--ignore-bot-releases` is set) are documented in the README.

## When to add detail flags

| Flag | Use when |
| ---- | -------- |
| `--full` | You need truncated PR bodies and nested commit lists for a deeper summary |
| `--include-files` | You need changed file paths (implies `--full`) |

Default (simple) mode is enough for most “what did I ship?” asks.

## Collecting Activity

Pick the flag that matches the user's requested timeframe:

```bash
# Today (default)
gh-recap --json

# Yesterday (morning catch-up)
gh-recap --yesterday --json

# Specific date / multi-day / custom range
gh-recap --date YYYY-MM-DD --json
gh-recap --days 7 --json
gh-recap --since YYYY-MM-DD --until YYYY-MM-DD --json

# Filters
gh-recap --org <org> --json
gh-recap --repo <owner/repo> --json
gh-recap --public --json
gh-recap --mask-private --json

# Deeper detail
gh-recap --yesterday --full --json
gh-recap --yesterday --include-files --json
```

Poster (human shareable image; still collect with JSON first if you also need to summarize):

```bash
gh-recap poster --style terminal --theme dark --out recap.png
gh-recap --json > recap.json && gh-recap poster --input recap.json --out recap.png
```

`--style` / `--theme` accept comma-separated lists or repeated flags; one fetch writes every combination. Add `--short` on busy days. (Every command also works as `gh recap ...` when installed as a `gh` extension.)

## Summarization Rules

1. **Group by outcome, not raw commit noise**: High-velocity AI coding creates dozens of commits per PR. Synthesize each PR and related direct commits into 1–2 crisp bullet points describing *what shipped or changed* and *why it matters*.
2. **Organize by repository**: Order repositories by impact (merged PRs & releases first).
3. **Highlight key signals**:
   - **Shipped / Merged** (PRs merged, Releases published)
   - **In Progress** (Open PRs, direct commits)
   - **Collaboration** (PR reviews, Issues opened)
4. **Stay concise & reply in chat**: Present the summary directly in the conversation (matching the user's language, e.g. Chinese). Do **not** write files to disk unless the user explicitly asks to save the recap.
5. **Handle empty windows cleanly**: If no activity is found, state that briefly and suggest checking `--yesterday` or `--days 7`.
6. **Surface truncation**: If any `cap:` warning is present, mention that the recap may be incomplete for that slice (without dumping the raw warning list unless useful).
