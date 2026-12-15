# gh-recap

[English](README.md) | **中文**

独立命令行工具（`gh-recap`）兼 `gh` CLI 扩展（`gh recap`）。它收集、去重并整理你在个人仓库和组织仓库里的每日 GitHub 活动（默认包含公开和私有仓库），输出干净的 Markdown、JSON，或可分享的 SVG/PNG 海报。面向高节奏的 AI 辅助开发。

## 截图

三种海报风格，分别展示浅色和深色主题（使用示例数据渲染）：

| 风格     | 浅色                                       | 深色                                      |
| -------- | ------------------------------------------ | ----------------------------------------- |
| receipt  | ![receipt 浅色](shots/receipt-light.png)   | ![receipt 深色](shots/receipt-dark.png)   |
| code     | ![code 浅色](shots/code-light.png)         | ![code 深色](shots/code-dark.png)         |
| terminal | ![terminal 浅色](shots/terminal-light.png) | ![terminal 深色](shots/terminal-dark.png) |

## 为什么做

AI agent 写代码、开 PR、评审、发布，一天 50–100 个 commit 之后，很难记清真正发生了什么。`gh-recap` 只做**快速、确定的数据收集和聚合**（把嘈杂的 commit 归到对应的 PR 和仓库下面），方便你直接扫一眼、交给 AI Agent（配套 Skill）总结，或导出一张海报分享。

## 安装

### 独立 CLI（推荐：支持 Shell 自动补全与压缩包升级）

```bash
curl -fsSL https://raw.githubusercontent.com/yuler/gh-recap/main/install.sh | sh
```

随时一键升级：

```bash
gh-recap upgrade
```

### GitHub CLI 扩展

```bash
gh extension install yuler/gh-recap
```

下文所有 `gh-recap ...` 命令在 `gh` 扩展模式下同样可以用 `gh recap ...` 调用。

`gh-recap` 会在拉取数据或渲染之前检查依赖：

- 环境变量 `GH_TOKEN` / `GITHUB_TOKEN`，或已登录的 [GitHub CLI](https://cli.github.com)（`gh auth login`）
- 海报格式为 PNG 时，`PATH` 里需要 `resvg`、`rsvg-convert`、`inkscape`、`magick` 之一

Markdown、JSON 和 SVG 海报不需要渲染器。`config`、`skill`、`completion`、`version`、`upgrade` 不需要 `gh`。

## AI Agent Skill

仓库里带了一份 [Agent Skill](./skills/gh-recap/SKILL.md)，支持用 Go 直接下载安装（无需 Node.js / `npx`）到全局 Agent 目录（`~/.agents/skills/gh-recap`、`~/.gemini/config/skills/gh-recap`、`~/.claude/skills/gh-recap`）：

```bash
gh-recap skill install
# 可选指定分支、tag 或 commit：
gh-recap skill install --ref main
# 查看安装状态或卸载：
gh-recap skill status
gh-recap skill uninstall
```

安装后可以直接说：

- *"Recap what I shipped on GitHub today"*
- *"帮我总结一下昨天在 GitHub 上做了什么"*
- *"Summarize my GitHub PRs from the last 7 days and generate a dark terminal-style poster"*

## 用法

```bash
# 今天的活动（系统时区 00:00 → 现在），Markdown 打到 stdout
gh-recap

# 昨天的活动（第二天早上回顾）
gh-recap --yesterday

# 指定日期或时间窗
gh-recap --date 2026-12-08
gh-recap --days 7
gh-recap --since 2026-12-01 --until 2026-12-07

# 过滤和格式
gh-recap --json
gh-recap --include-files
gh-recap --public
gh-recap --mask-private
gh-recap --org my-org --repo owner/name --user octocat
```

`--public` 只读公开仓库；`--mask-private` 会保留私有仓库及统计数据（数量、`+add/-del` 等），但对仓库名、标题、URL 等敏感内容脱敏打码（海报中渲染为深浅错落的马赛克像素块）。默认完整读取公开和私有仓库。

### Shell 自动补全

```bash
gh-recap completion bash --help
gh-recap completion zsh --help
gh-recap completion fish --help
gh-recap completion powershell --help
```

## 收集范围（以及明确不做的事）

`gh-recap` 在几处有意保持不完整，方便 Agent 和人信任输出边界：

| 来源 | v1 实际范围 |
| ---- | ----------- |
| 已合并 PR | `author:@me` **且** 在窗口内 `merged:` —— 你作为 maintainer 合并但不是作者的 PR 不在范围内（除非同时出现在你的 review / 更新里） |
| 你发起的 PR | 来自贡献图；未合并的 open PR 可能因窗口内的 `createdAt` **或** `updatedAt` 进入结果（含非人工更新噪声） |
| Reviews | 窗口内你提交的评审 |
| Issues | 仅窗口内**创建**的 Issue —— 不含评论、关闭或指派 |
| Direct commits | 已发现仓库上、作者为你的 commit，并去掉已归入捕获 PR 的 SHA |
| Releases | 仅针对已通过 commits / PRs / reviews / issues 发现的仓库；发布者**不**按 `@me` 过滤，bot 发布的 release（如 `github-actions[bot]`）默认包含。加 `--ignore-bot-releases` 可排除。若某天只有 release、该仓库没有其它活动，可能漏掉 |

### 硬上限

到达固定上限后停止拉取。命中上限时会向 `warnings` 追加稳定的 `cap:<name>: …` 字符串（同时打到 stderr；Markdown 还会有简短的 `> warnings:` 页脚）：

- 贡献桶：每类最多 **100** 个仓库（`maxRepositories: 100`）
- 单仓 PR / review / issue 贡献：各 **100** 条（`contributions(first: 100)`）
- PR 内嵌 commits / files：各前 **100**
- 已合并 PR 搜索：**50 × 10** 页（≤ **500** 条）
- Direct commits：每仓 ≤ **1000**（`100 × 10` 页）
- Releases：每仓 ≤ **500**（`100 × 5` 页）

## 配置

配置文件位置依次是 `$GH_RECAP_CONFIG`、`$XDG_CONFIG_HOME/gh-recap/config.yaml`、`~/.config/gh-recap/config.yaml`。命令行参数覆盖文件里的值。

```bash
gh-recap config init
gh-recap config init --config ~/dotfiles/gh-recap.yaml
gh-recap config init --overwrite
gh-recap config path
```

`config init` 会写出一份带英文注释的 YAML，内容是当前默认值（style `code,receipt,terminal`，theme `light,dark`，`outdir`，`public` 等）。`timezone` 会写成当前系统的 IANA 时区；手写配置里留空则用系统时区。文件已存在时不会覆盖，除非加上 `--overwrite`。

## 海报模式（`gh-recap poster`）

从 GitHub 活动，或从已保存的 `gh-recap --json` 输出，生成可分享的 SVG 或 Retina PNG。

```bash
# 今天的活动，默认 receipt 风格、light 主题
gh-recap poster

# 指定风格和主题；格式从 --out 的扩展名推断
gh-recap poster --yesterday --style terminal --theme dark --out recap.png
gh-recap poster --days 7 --style code --out weekly.svg

# 目录里会放带日期的文件名：tmp/gh-recap-<date>.png
gh-recap poster --yesterday --out tmp

# 一次拉取，写出每种 style 和 theme。目录里每种组合一个文件。
# 默认的 receipt 和 light 也会写进文件名，方便区分：
# tmp/gh-recap-<date>-receipt-light.png、...-code-dark.png，以此类推。
# 只出一张、没有额外 style 或 theme 时，文件名仍是 gh-recap-<date>.png。
gh-recap poster --yesterday --style all --theme all --out tmp

# 活动很多时，每个仓库最多 4 条、最多 6 个仓库，其余收成 "+N more"
gh-recap poster --yesterday --short

# 分享海报时保留私有仓库统计，但对敏感名称和标题打码
gh-recap poster --yesterday --mask-private --out recap.png

# 自定义标题
gh-recap poster --title "Weekly Ship Log"

# 从保存的 JSON 或管道渲染
gh-recap --json > recap.json && gh-recap poster --input recap.json --out recap.png
gh-recap --json | gh-recap poster --input - --out recap.png
```

| Flag       | Values                                         | Default                      |
| ---------- | ---------------------------------------------- | ---------------------------- |
| `--style`  | `code`, `receipt`, `terminal`, `all`（可重复） | `receipt`                    |
| `--theme`  | `light`, `dark`, `all`（可重复）               | `light`                      |
| `--out`    | `*.svg`、`*.png`、目录，或 `-`                 | `gh-recap-<date>.png`        |
| `--format` | `svg`, `png`                                   | 从 `--out` 推断，否则 png    |
| `--input`  | gh-recap JSON 文件，或 `-`                     | 现场收集活动                 |
| `--title`  | 任意文本                                       | 该风格自己的标题             |
| `--short`  | 开关                                           | 关闭（全部列出）             |

风格：

- `receipt`：720px 热敏小票，锯齿边缘、diff 合计和条形码。
- `code`：1200px 编辑器窗口里的 TypeScript 片段。
- `terminal`：1200px 终端窗口，把 `gh-recap` 输出画成树。

海报使用系统等宽字体（`JetBrains Mono`、`SF Mono`、`Menlo`、`Consolas`）和系统 emoji 字体。

> **PNG 导出：** SVG 由纯 Go 生成，没有运行时依赖。导出 `.png` 会使用 `PATH` 里第一个可用的渲染器（`resvg`、`rsvg-convert`、`inkscape` 或 `magick`）。这些渲染器会把彩色 emoji 画成空白或黑色，所以安装了 Noto Color Emoji 时，会先把彩色位图嵌进 SVG 再栅格化。

## Agent 用的 JSON

`gh recap --json` 带有 `"schema_version": 1`，以及可选的 `warnings`（含 `cap:` 截断信号）。字段说明见 [docs/json.md](./docs/json.md)。

## 设计

完整架构见 [DESIGN.md](./DESIGN.md)。

[English](README.md)
