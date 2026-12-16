<div align="center">

[English](README.md) · 简体中文

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/public/brand/agore-skill-dark.svg">
  <img alt="Agore SKILL" src="docs/public/brand/agore-skill-light.svg" width="640">
</picture>

# Agore SKILL

[![CI](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml/badge.svg)](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml)
[![CodeQL](https://img.shields.io/badge/CodeQL-enabled-brightgreen?logo=github)](.github/workflows/codeql.yml)
[![Go Reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/agore-dev/agore-skill)
[![Go Report Card](https://img.shields.io/badge/go%20report%20card-pending-yellow)](https://goreportcard.com/report/github.com/agore-dev/agore-skill)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![OpenSSF Scorecard](https://img.shields.io/badge/OpenSSF%20Scorecard-pending-yellow)](https://scorecard.dev/viewer/?uri=github.com/agore-dev/agore-skill)
[![OpenSSF Best Practices](https://img.shields.io/badge/OpenSSF%20Best%20Practices-ready-brightgreen)](OPENSSF.md)
[![Docs](https://img.shields.io/badge/docs-EN%20%2F%20%E4%B8%AD%E6%96%87-blue)](docs/README.md)

`agore-skill` 是面向 [Agent Skills](https://agentskills.io) 的生产端 SDLC CLI。它负责初始化仓库、脚手架生成新的 Skill、展示每个 Skill 的上下文占用、强制执行确定性 lint 规则，并通过独立的 Git Tag 发布 Skill。它与 `npx skills`（skills.sh）等负责安装 Skill 的消费端工具严格正交；本 CLI 负责构建与发布 Skill。

</div>

两条不变式在任何地方都成立：

- **Git Tag 是版本的唯一事实来源。** Skill 的版本保存在 Git Tag（`<skill-name>/vX.Y.Z`，单 Skill 仓库也可用 `vX.Y.Z`）中；`release` 绝不通过改写 `SKILL.md` 来递增版本。
- **`lint --fix` 是唯一的修复入口。** 它原子地修复安全的 frontmatter 与脚本权限问题；其他命令不会修改 Skill 文件。

## 演示

![agore-skill inspect：L1/L2/L3 上下文占用面板](docs/public/demos/inspect.gif)

*`agore-skill inspect` 展示每个 Skill 的 L1 元数据预算、L2 正文预算，以及带逐文件 Token 计数的 L3 渐进式披露树。*

## 特性

- **五个 SDLC 命令**：`init`、`create`、`inspect`、`lint`、`release` — 顶层命令仅有这些。评测能力由独立的 [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI 提供。
- **L1/L2/L3 检查**：L1 元数据（name + description）Token，L2 `SKILL.md` 正文 Token 与行数，以及覆盖 `references/`、`scripts/` 与 `assets/` 的 L3 渐进式披露树，含逐文件 Token 计数，并标记孤儿文件与失效引用。
- **10 条确定性 lint 规则**（`SPEC-001` … `SEC-002`）：完全离线，固定严重级别（`Error`/`Warning`），支持按 Skill `ignore` 列表以及 `--strict`、`--json` 与 SARIF 2.1.0（`--sarif`）输出。`create` 脚手架的模板开箱即通过 lint。
- **惰性原子自动修复**：`lint --fix` 单轮应用安全修复（frontmatter 键/名称规范化与脚本 `+x`），原子写入并逐字节保留 Markdown 正文；`--fix-dry-run` 打印简洁 unified diff 且不落盘。
- **独立 Tag**：monorepo 中每个 Skill 都由自己的 Tag 版本化；单 Skill 根仓库可以使用普通的 `vX.Y.Z`。
- **确定性打包**：`release` 固定构建 `.zip` + `.tar.gz` 归档，顶层目录为 `<skill-name>/`，支持 `skill.exclude` 过滤、SHA-256 校验和与路径级 changelog。
- **GitHub 发布器**：通过使用 `GITHUB_TOKEN` 的 GitHub REST API 创建 release 并以裸二进制流上传归档产物；可选的 ClawHub 发布器使用 `CLAWHUB_TOKEN` 直接流式上传过滤后的 Skill 目录。
- **快照模式**：`release --snapshot` 在本地以 `v0.0.0-snapshot` 打包 — 不打 Git Tag、不要求干净工作树、不上传，且无需 `agore.yaml` 即可运行。
- **零配置**：没有 `mode` 字段；Skill 路径默认为 `.` 与 `skills/*`，`inspect`、`lint` 与 `release --snapshot` 无需 `agore.yaml` 即可运行。评测不在本 CLI 内，请单独安装 `agore-eval`。
- **双语文档**：英文与中文，按两类受众（User、Contributor）× Diátaxis 四象限组织。

## 安装

```bash
brew install agore-dev/tap/agore-skill
```

开发场景从源码构建，使用 [mise](https://mise.jdx.dev) 固定整套工具链（Go、golangci-lint、goreleaser、govulncheck、VHS、act）：

```bash
git clone https://github.com/agore-dev/agore-skill
cd agore-skill
mise install      # 固定版本的 Go、Node、pnpm、lint 与 release 工具
mise run build    # 产出 bin/agore-skill
export PATH="$PWD/bin:$PATH"
agore-skill --help
agore-skill --version   # 本地构建报告 "dev"
```

## 快速开始

```bash
agore-skill init --yes
agore-skill create demo-skill -t progressive \
  -d "Use when testing the agore-skill lifecycle end to end."
agore-skill inspect
agore-skill lint --strict
agore-skill release --skill demo-skill --snapshot --clean
```

你会得到：当前目录下的 `agore.yaml`；包含 `SKILL.md` 与 `references/guide.md` 的 `skills/demo-skill/`（`progressive` 模板 lint 结果为零错误、零警告）；`lint --strict` 以 `0` 退出并输出 `✓ No lint issues found.`；以及一个 `dist/` 目录，内含 `demo-skill_v0.0.0-snapshot.zip`、`demo-skill_v0.0.0-snapshot.tar.gz`、`demo-skill_v0.0.0-snapshot_checksums.txt` 和 `demo-skill_v0.0.0-snapshot_CHANGELOG.md`。

完整文档为双语，位于 `docs/` 下的 Fumadocs 站点（中文在 `/zh`，英文在 `/en`；站点根路径是语言选择页）。本地开发用 `pnpm --dir docs dev` 启动 dev server；生产构建是 `mise run docs:build`。

## 命令

| 命令 | 说明 |
| --- | --- |
| `agore-skill init` | 为当前仓库创建 `agore.yaml`。 |
| `agore-skill create [name]` | 脚手架一个新的 Agent Skill（`minimal`、`progressive`、`scripted` 模板）。 |
| `agore-skill inspect [target...]` | 展示一个或多个 Skill 的上下文占用。 |
| `agore-skill lint [target...]` | 对一个或多个 Skill 运行确定性静态检查；`--fix`/`--fix-dry-run` 应用或预览安全修复。 |
| `agore-skill release` | 对一次 Skill 发布执行 lint、打包与发布。 |

评测特意**不是**子命令：请单独安装并直接运行 [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI。每个命令都接受 `--config`（`agore.yaml` 的路径）、`--verbose` 与 `--no-color`；非 TTY 输出与 `NO_COLOR` 会自动降级为纯文本。完整 flag 矩阵见[用户文档](docs/content/docs/zh/user/reference/cli.mdx)中的 CLI 参考。

### 配置

最小 `agore.yaml`（`agore-skill init --yes` 生成的内容）：

```yaml
version: 1
project:
  name: my-skills
  repository: ""
workspace:
  base: main
skill:
  paths:
    - .
    - skills/*
  exclude:
    - evals/**
    - tests/**
    - '**/*_test.*'
  lint:
    strict: false
    ignore: []
    budgets:
      description_max_tokens: 120
      body_max_tokens: 2500
      body_max_lines: 300
  release:
    publishers:
      - type: github
```

### Tag 格式

- **标准**：`<skill-name>/vX.Y.Z`（例如 `diataxis/v1.2.0`）— 每个 Skill 一个 Tag，在 monorepo 中版本独立。
- **单 Skill 根仓库**：普通 `vX.Y.Z`（例如 `v1.2.0`）仅在工作区恰好包含一个 Skill 时有效；它绑定到该 Skill。

## 开发

所有工具都固定在 [`mise.toml`](mise.toml) 中，并通过 mise 任务使用：

| 任务 | 作用 |
| --- | --- |
| `mise run ci` | 构建、vet、测试（含竞态检测）并强制覆盖率门槛。 |
| `mise run lint` | golangci-lint、actionlint、shellcheck 与 `goreleaser check`。 |
| `mise run security` | `govulncheck` 漏洞扫描。 |
| `mise run e2e` | 在临时目录中完整走一遍 CLI 生命周期（init → create → inspect → lint → snapshot release）。 |
| `mise run docs:build` | Fumadocs 站点的生产构建。 |
| `mise run ci:act` | 用 [act](https://github.com/nektos/act) 在本地运行 CI workflow（需要 Docker）。 |
| `mise run release:act-dry-run` | 以 GoReleaser 快照方式在本地运行 release workflow。 |
| `mise run docs:vhs` | 将 `docs/vhs/` 中的 VHS 终端录屏渲染到 `docs/public/demos/`。 |

当前状态：测试覆盖率高于 **90.0%** 门槛（`scripts/coverage.sh`），Go 模块下限为 `go 1.26.0`，mise 固定了最新带安全补丁的工具链（**Go 1.26.12**），因此 `govulncheck` 没有可达的标准库发现；docs 站点使用 **Node 24** 与 **pnpm 10**。`mise run check` 运行完整的本地门槛（ci、lint、security、docs:build、e2e）。参见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 发布

- **CLI 发布**由 [GoReleaser](https://goreleaser.com)（`.goreleaser.yaml`）在 `v*` Tag 上发布，并使用 [cosign](https://github.com/sigstore/cosign) 签名（`.github/workflows/release.yml`）。手动 workflow dispatch 默认为快照 dry run，从不发布或签名。
- **Skill 发布**使用独立的 `<skill>/vX.Y.Z` Tag 命名空间，从不触发 CLI release workflow；`release` 命令负责对它们执行 lint、打包与（可选的）发布。
- **快照模式**（`release --snapshot`，或 GoReleaser 快照）在本地生成产物，不带任何 Tag 或上传。
- **尚未执行过真实发布**；流水线已为第一个 Tag 就绪。

## 文档

Fumadocs 站点（`docs/`）是双语的 — 英文与中文，站点根路径为语言选择页 — 每个 locale 都有 **User** 与 **Contributor** 两类受众，各自按 Diátaxis 四象限（教程、操作指南、参考、解释）组织。文档使用自定义 MDX 组件（`FileTree`、`Terminal`、`Mermaid` 图，以及由 `mise run docs:vhs` 渲染的 [VHS](https://github.com/charmbracelet/vhs) 终端录屏）。

- 入口：`docs/content/docs/en/index.mdx`、`docs/content/docs/zh/index.mdx`
- 用户参考（命令、lint 规则、发布格式、JSON schemas）：`docs/content/docs/zh/user/reference/`
- 贡献者参考（架构、CI workflows、mise 任务、发布流程）：`docs/content/docs/zh/contributor/reference/`

## 贡献

欢迎贡献 — 从 [CONTRIBUTING.md](CONTRIBUTING.md) 与贡献者文档开始。Pull request 必须通过 `mise run check`；面向用户的改动需要附带测试，语句覆盖率保持在 90% 或以上。

## 安全

漏洞请通过 **GitHub 私有安全通告** 报告，绝不使用公开 issue：见 [SECURITY.md](SECURITY.md)。供应链状况记录在 [SECURITY-INSIGHTS.yml](SECURITY-INSIGHTS.yml) 与 [OPENSSF.md](OPENSSF.md) 中。

## 支持

Bug 报告与功能请求发到 [GitHub Issues](https://github.com/agore-dev/agore-skill/issues)，并遵循 issue 模板；应包含的内容见 [SUPPORT.md](SUPPORT.md)。

## 治理

维护者模型、惰性共识、release-manager 角色、决策记录与分支保护建议见 [GOVERNANCE.md](GOVERNANCE.md)。

## 变更日志

所有重要变更都记录在 [CHANGELOG.md](CHANGELOG.md)（Keep a Changelog 格式；项目早于其首次发布，所以所有内容都在 *Unreleased* 之下）。

## OpenSSF 状态

本仓库面向 OpenSSF Best Practices 计划与 OpenSSF Scorecard。workflows 与策略文件均已就绪；徽章将在仓库变为公开后激活。就绪详情与确切的激活清单见 [OPENSSF.md](OPENSSF.md)。

## 许可证

[Apache-2.0](LICENSE) — Copyright 2026 Agore。第三方工具链与 actions 固定在 [`mise.toml`](mise.toml) 与 workflow 文件中。
