# gh-recap JSON (`--json`)

Short notes for Agents parsing `gh recap --json`. This is **not** a full JSON Schema.

## Contract

| Field             | Type     | Notes |
| ----------------- | -------- | ----- |
| `schema_version`  | integer  | Currently `1`. Bump only on breaking JSON changes. |
| `user`            | string   | GitHub login collected for |
| `from` / `to`     | RFC3339  | Window bounds (with offset) |
| `timezone`        | string   | Window timezone name |
| `summary`         | object   | Aggregate counters (`active_repos`, `prs_authored`, `prs_merged`, …) |
| `repos`           | array    | Per-repo activity (`repo`, `url`, `is_private`, `pull_requests`, `reviews`, `direct_commits`, `issues`, `releases`) |
| `warnings`        | string[] | Optional. Fetch errors (plain language) and truncation signals |

Prefer `--json` for pipelines. Markdown is for humans and may include HTML fold comments when `--full` is set.

## `warnings` and `cap:`

- Entries with prefix `cap:<name>: …` mean a hard collection limit was hit; do **not** assume a complete universe.
- Other entries are soft fetch failures (e.g. a single repo enrichment error).
- The same strings are printed on stderr; Markdown adds a short `> warnings:` footer when non-empty.

See README for activity scope and the numeric hard caps behind each `cap:` name.
