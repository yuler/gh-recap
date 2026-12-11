# gh-recap Design Spec

## 1. Problem & Goal

In an AI-first coding workflow (AI writes code → PR → Agent review → human tests → merge & release), daily commit volume easily reaches 50–100 commits across multiple repositories. By evening (or the next morning), it's hard to recall what was actually built, merged, or released.

**Goal:** Build a fast Go CLI (`gh-recap`, also installable as a `gh` CLI extension `gh recap`) that gathers, deduplicates, and structures a user's GitHub activities into clean Markdown, JSON, or shareable SVG/PNG posters, paired with an in-repo Agent Skill for AI-powered daily summaries.

## 2. Core Decisions

| Dimension       | Decision                                                                                                                                                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Product Form    | Dual-mode single binary: standalone `gh-recap` (via `install.sh` / `go install`) and GitHub CLI extension (`gh recap`); authenticates via `GH_TOKEN`/`GITHUB_TOKEN` or `gh auth`                                                          |
| Tech Stack      | Go + `spf13/cobra` + `cli/go-gh/v2` (single binary, zero runtime deps for MD/JSON/SVG; optional local PNG rasterizer for `poster`; Release publishes raw binaries for `gh extension` plus `.tar.gz`/`.zip` + `checksums.txt` for standalone) |
| Responsibility  | CLI **only** collects, deduplicates, groups, and formats data (no LLM dependency); AI summary lives in Skill                                                                                                                               |
| Activity Scope  | All accessible repos (personal + org, public + private) by default; `--public` reads public only. Merged PRs = authored+merged; Issues = created only; open PRs via created/updated; Releases on discovered repos (author != @me; bots included unless `--ignore-bot-releases`) |
| Time Window     | Stateless window flags: default `today` (system timezone 00:00 → now, or `timezone` in config); supports `--yesterday`, `--date`, `--since`/`--until`, `--days N`                                                                          |
| Attribution     | Default `@me` (auto-exclude pure bots like `dependabot`, `github-actions` from commits; releases include bots unless `--ignore-bot-releases`); supports `--user`, `--org`, `--repo`                                                        |
| Aggregation     | Grouped by `Repo → PRs (title, state, +add/-del) + Direct commits + Issues/Releases`; `--full` adds truncated PR bodies & nested PR commits; `--include-files` adds changed file paths                                                     |
| Output Format   | Clean Markdown to stdout by default (pretty-rendered on TTY via glamour); `--json` for machine-readable schema; `poster` subcommand for SVG/PNG posters                                                                                    |
| Subcommands     | Root (`gh-recap`) collects directly; `poster` (`--style`/`--theme`/`--out`/`--format`/`--input`/`--title`/`--short`), `config init`/`path`, `completion <shell>`, `upgrade`, `version`                                                     |
| Companion Skill | Maintained in this repo (`skills/gh-recap/SKILL.md`); summarizes in chat by default without forcing file writes                                                                                                                            |

## 3. Similar Tools Surveyed

| Tool                      | Positioning                                          | Difference from `gh-recap`                                                         |
| ------------------------- | ---------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ikura-hamu/gh-recap`     | Interactive TUI "Spotify Wrapped" year-in-review     | Visual/annual TUI slides; not a fast daily structured data collector for Agents    |
| `sgoedecke/gh-standup`    | `gh` extension with built-in GitHub Models / Copilot | Couples LLM inside CLI for standup prose; lacks Agent-first decoupled JSON/MD      |
| `standup` / `standup-cli` | Standalone local git commit summarizers              | Local repos only; misses GitHub PRs, reviews, issues, releases, and cross-org data |

## 4. Data Collection Strategy (Anti-Noise & Completeness)

GitHub's `/users/{user}/events` REST endpoint is capped at 300 events and drops commits in large pushes (>20 commits). Instead, `gh-recap` combines:

1. **GraphQL `contributionsCollection(from, to)` + merged PR search** — discovers active repositories, authored PRs, reviews submitted, Issues **created**, and commit counts per repo across personal + org + private repos. Merged PRs are discovered separately with `is:pr author:<login> merged:<from>..<to>` (authored+merged only — maintainer-only merges are out of scope).
   - `from`/`to` are formatted in the window timezone. The collection reads the calendar date from that string and ignores the clock; converting local midnight to UTC shifts the day backward in zones ahead of UTC.
   - The collector still re-filters every returned node against its own timestamp (`mergedAt` for merged PRs, `createdAt`/`updatedAt` for open PRs, `submittedAt` for reviews, `createdAt` for issues), because a day bucket is wider than an exact window. The merged-PR `search` query already filters correctly server-side. Open PRs can appear from `updatedAt` alone (including non-human noise).
   - Hard caps emit `cap:<name>: …` warnings (JSON `warnings`, stderr, Markdown footer): contribution buckets `maxRepositories: 100`, per-repo `contributions(first: 100)`, PR `commits`/`files` first 100, merged-PR search ≤500 (50×10), direct commits ≤1000/repo, releases ≤500/repo. See README.
2. **REST / GraphQL enrichment (concurrent per repo)** — for repos already discovered above, fetches PR metadata (`+additions/-deletions`, state, mergedAt, optional truncated body/commit SHAs via `--full`, optional changed files via `--include-files`), non-PR direct commits (deduplicated against PR commit SHAs), and Releases published in the window. Release authors are not filtered to `@me` and bot-authored releases are included by default (`--ignore-bot-releases` excludes them); a release-only day can miss repos with no other activity.
3. **Deduplication & Noise Reduction** — commits belonging to a PR are deduplicated against direct commits (and nested under that PR with `--full`); merge commits and bot-authored noise are filtered cleanly.

## 5. Repo Layout

```text
gh-recap/
├── main.go               # Root Cobra command & recap collection entry point
├── cmd_poster.go         # `poster` subcommand & flag completions
├── cmd_config.go         # `config init` / `config path` subcommands
├── cmd_upgrade.go        # `upgrade` subcommand
├── cmd_version.go        # `version` subcommand
├── install.sh            # Standalone curl installer (.tar.gz + SHA256)
├── go.mod
├── internal/
│   ├── config/           # YAML config loading, init, & timezone resolution
│   ├── deps/             # Auth check (GH_TOKEN/GITHUB_TOKEN or `gh auth`)
│   ├── format/           # Markdown, TTY pretty, & JSON renderers
│   ├── github/           # GraphQL & REST collectors, pagination, dedup & filtering
│   ├── model/            # Normalized activity structs
│   ├── poster/           # Pure-Go SVG poster styles (code, receipt, terminal) & PNG export
│   ├── ui/               # Interactive TTY animation (fetch + poster scenes)
│   ├── upgrade/          # Self-upgrade via GitHub Release archives + SHA256
│   └── window/           # Time-window resolution
├── skills/
│   └── gh-recap/
│       └── SKILL.md      # Companion AI Agent Skill
├── .github/workflows/    # CI & dual-mode release workflow (raw bins + archives)
├── DESIGN.md
└── README.md
```
