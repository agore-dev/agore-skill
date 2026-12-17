<div align="center">

<a href="https://skill.agore.dev/zh">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.svg" />
    <img alt="agore-skill — 像发布软件一样发布 Agent Skills" src=".github/assets/banner-dark.svg" width="100%" />
  </picture>
</a>

<br />

[English](README.md) | **简体中文**

<br />

[![CI](https://img.shields.io/github/actions/workflow/status/agore-dev/agore-skill/ci.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=CI)](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/agore-dev/agore-skill?style=flat-square&logo=github&label=Release&color=0B6B4B)](https://github.com/agore-dev/agore-skill/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/agore-dev/agore-skill?style=flat-square&logo=go&logoColor=white&label=Go&color=007D9C)](go.mod)
[![Platforms](https://img.shields.io/badge/Platforms-macOS%20%7C%20Linux%20%7C%20Windows-152D4F?style=flat-square&logo=linux&logoColor=white)](.goreleaser.yaml)
[![License](https://img.shields.io/github/license/agore-dev/agore-skill?style=flat-square&color=5146B8)](LICENSE)

[![Docs](https://img.shields.io/badge/Docs-skill.agore.dev-0B6B4B?style=flat-square&logo=readthedocs&logoColor=white)](https://skill.agore.dev/zh/docs)
[![Stars](https://img.shields.io/github/stars/agore-dev/agore-skill?style=flat-square&logo=github&color=D97706)](https://github.com/agore-dev/agore-skill)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-0B6B4B?style=flat-square&logo=github&logoColor=white)](CONTRIBUTING.md)
[![Agent Skills Spec](https://img.shields.io/badge/Spec-Agent%20Skills-5146B8?style=flat-square)](https://agentskills.io)
[![X @yufeiminds](https://img.shields.io/badge/X-@yufeiminds-111318?style=flat-square&logo=x&logoColor=white)](https://x.com/yufeiminds)

<p><strong>像发布软件一样发布 Agent Skills：离线、确定性、基于独立 Git Tag 版本化。</strong></p>

[在线文档](https://skill.agore.dev/zh/docs) · [快速开始](#快速开始) · [录屏演示](#录屏演示) · [CLI 参考](https://skill.agore.dev/zh/docs/reference/cli) · [X @yufeiminds](https://x.com/yufeiminds)

</div>

---

## 简介

**`agore-skill`** 是面向 [Agent Skills](https://agentskills.io) 的生产端 SDLC 命令行工具。它在单个轻快的 Go 二进制文件中整合了仓库初始化、Skill 脚手架生成、L1/L2/L3 上下文占用分析、静态 lint 与原子自动修复，以及基于独立 Git Tag 的可复现发布流程。

它与 `npx skills`（skills.sh）等负责安装 Skill 的消费端工具严格正交，专注于 Skill 的构建、校验与交付，并始终坚持两条核心不变式：

- **Git Tag 是版本的唯一事实来源（SSOT）。** 每个 Skill 使用 `<skill>/vX.Y.Z`（单 Skill 仓库兼容 `vX.Y.Z`）管理版本，`release` 绝不改写 `SKILL.md`。
- **所检即所发，离线确定性。** `inspect`、`lint` 与 `release` 共用同一套文件过滤管道，`lint --fix` 原子修复安全的 frontmatter（头部元数据）与脚本权限问题。

## 录屏演示

<div align="center">
  <img src="docs/public/demos/workflow-inspect.gif" alt="agore-skill inspect：L1/L2/L3 上下文占用面板" width="100%" />
  <p><em><code>agore-skill inspect</code>：展示 L1 元数据预算、L2 正文预算，以及带逐文件 Token 计数的 L3 渐进式披露树。</em></p>
</div>

<details>
<summary><strong>更多录屏：</strong>交互式 <code>create</code> 表单与 <code>lint --strict</code> + 快照 <code>release</code></summary>

<br />

<div align="center">
  <img src="docs/public/demos/create.gif" alt="agore-skill create 交互式 TUI 脚手架" width="100%" />
  <p><em><code>agore-skill create</code>：交互式 TUI 表单，支持 <code>minimal</code>、<code>progressive</code> 与 <code>scripted</code> 三套模板。</em></p>
  <br />
  <img src="docs/public/demos/lint-release.gif" alt="agore-skill lint --strict 与 release --snapshot" width="100%" />
  <p><em><code>agore-skill lint --strict</code> 与 <code>release --snapshot</code>：静态门禁、确定性归档、SHA-256 校验和与变更日志。</em></p>
</div>

</details>

> 访问 [skill.agore.dev](https://skill.agore.dev/zh) 查看每个命令的完整 VHS 终端录屏。

## 核心特性

- **五个 SDLC 核心命令**：`init`、`create`、`inspect`、`lint` 与 `release` 覆盖从建仓到发布的完整链路（评测由独立的 [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI 提供）。
- **L1 / L2 / L3 上下文预算**：离线估算元数据、`SKILL.md` 正文以及 `references/`、`scripts/`、`assets/` 的 Token 占用，并标出失效引用与孤儿文件。
- **10 条确定性 lint 规则与原子 `--fix`**：内置 `SPEC-001` 至 `SEC-002` 静态检查，支持 `--strict`、`--json`、GitHub Code Scanning SARIF 2.1.0（`--sarif`）与 `--fix-dry-run` 预览。
- **独立 Tag 版本管理**：原生支持 monorepo 中的 `<skill>/vX.Y.Z` 独立 Tag 与单 Skill 仓库的 `vX.Y.Z`，不产生版本号提交。
- **可复现的发布产物**：构建字节级一致的 `.zip` 与 `.tar.gz` 归档、SHA-256 校验和及路径级变更日志，支持发布到 GitHub Releases 与 ClawHub。
- **零配置与快照模式**：无需 `agore.yaml` 即可运行 `inspect`、`lint` 与 `release --snapshot`，本地无 Tag、无上传即可验证完整打包产物。

## 快速开始

通过 Homebrew 安装（或从 [GitHub Releases](https://github.com/agore-dev/agore-skill/releases) 下载预编译二进制文件）：

```bash
brew install agore-dev/tap/agore-skill
```

从空仓库一键跑通完整生命周期与本地快照打包：

```bash
agore-skill init --yes
agore-skill create demo-skill -t progressive \
  -d "Use when testing the agore-skill lifecycle end to end."
agore-skill inspect
agore-skill lint --strict
agore-skill release --skill demo-skill --snapshot --clean
```

更多内容（如使用 `mise` 从源码构建、配置 CI 门禁与正式发布流程）请查阅 [5 分钟快速开始](https://skill.agore.dev/zh/docs/quickstart)。

## 文档与社区

| 文档入口 | 内容说明 |
| --- | --- |
| [快速开始](https://skill.agore.dev/zh/docs/quickstart) | 安装 CLI，5 分钟完成从建仓到快照发布 |
| [CLI 命令参考](https://skill.agore.dev/zh/docs/reference/cli) | 全部 5 个命令的参数选项、默认值与退出码 |
| [Lint 与上下文预算](https://skill.agore.dev/zh/docs/guides/lint-and-budgets) | 读懂 L1/L2/L3 面板、PR `--strict` 门禁、`--fix` 与 SARIF 集成 |
| [打包与发布](https://skill.agore.dev/zh/docs/guides/release) | 使用独立 Git Tag 发布到 GitHub Releases 或 ClawHub |
| [配置参考](https://skill.agore.dev/zh/docs/reference/config) | 完整的 `agore.yaml` 字段、预算阈值、过滤规则与发布器配置 |
| [AI / Agent 文档（`llms.txt`）](https://skill.agore.dev/llms.txt) | 面向 AI Agent 的全站 Markdown 页面索引 |

**社区交流**：[参与贡献](CONTRIBUTING.md) · [安全策略](SECURITY.md) · [问题反馈](https://github.com/agore-dev/agore-skill/issues) · [X @yufeiminds](https://x.com/yufeiminds) · [agore.dev](https://agore.dev)

**许可证**：[Apache-2.0](LICENSE) © 2026 Agore。
