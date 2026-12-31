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

> **Beta（`v0.x` 滚动 minor 版本）声明。** `agore-skill` 当前处于 Beta 阶段，按 `v0.x` minor 版本滚动发布；在 `v1.0` 发布前，CLI 参数、`agore.yaml` 与 JSON 输出仍可能发生破坏性变更。

<br />

[![CI](https://img.shields.io/github/actions/workflow/status/agore-dev/agore-skill/ci.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=CI)](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/agore-dev/agore-skill?style=flat-square&logo=github&label=Release&color=0B6B4B)](https://github.com/agore-dev/agore-skill/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/agore-dev/agore-skill?style=flat-square&logo=go&logoColor=white&label=Go&color=007D9C)](go.mod)
[![Platforms](https://img.shields.io/badge/Platforms-macOS%20%7C%20Linux%20%7C%20Windows-152D4F?style=flat-square&logo=linux&logoColor=white)](.goreleaser.yaml)
[![License](https://img.shields.io/github/license/agore-dev/agore-skill?style=flat-square&color=5146B8)](LICENSE)

[![Docs](https://img.shields.io/badge/Docs-skill.agore.dev-0B6B4B?style=flat-square&logo=readthedocs&logoColor=white)](https://skill.agore.dev/zh/docs)
[![Stars](https://img.shields.io/github/stars/agore-dev/agore-skill?style=flat-square&logo=github&color=D97706)](https://github.com/agore-dev/agore-skill)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-0B6B4B?style=flat-square&logo=github&logoColor=white)](CONTRIBUTING.md)
[![AAIF AgentSkills Spec](https://img.shields.io/badge/Spec-AAIF%20AgentSkills-5146B8?style=flat-square)](https://agentskills.io)
[![X @yufeiminds](https://img.shields.io/badge/X-@yufeiminds-111318?style=flat-square&logo=x&logoColor=white)](https://x.com/yufeiminds)

<p><strong>像发布软件一样发布 Agent Skills：离线、确定性、基于独立 Git Tag 版本化。</strong></p>

[在线文档](https://skill.agore.dev/zh/docs) · [快速开始](https://skill.agore.dev/zh/quickstart) · [录屏演示](#录屏演示) · [CLI 参考](https://skill.agore.dev/zh/docs/reference/cli) · [X @yufeiminds](https://x.com/yufeiminds)

</div>

---

## 简介

**`agore-skill`** 是原生兼容 Agentic AI Foundation（AAIF）[AgentSkills 规范](https://agentskills.io)的生产端 SDLC 命令行工具，确保产出的 Skill 可在各类兼容 Agent 间无缝迁移。它在单个轻快的 Go 二进制文件中整合了仓库初始化、Skill 脚手架生成、L1/L2/L3 上下文占用分析、静态 lint 与原子自动修复，以及基于独立 Git Tag 的可复现发布流程。

它与 `npx skills`（skills.sh）等负责安装 Skill 的消费端工具严格正交，专注于 Skill 的构建、校验与交付，并始终坚持两条核心不变式：

- **Git Tag 是版本的唯一事实来源（SSOT）。** 每个 Skill 使用 `<skill>/vX.Y.Z`（单 Skill 仓库兼容 `vX.Y.Z`）管理版本，`release` 绝不改写 `SKILL.md`。
- **所检即所发，离线确定性。** `inspect`、`lint` 与 `release` 共用同一套文件过滤管道，`lint --fix` 原子修复安全的 frontmatter（头部元数据）与脚本权限问题。

## 一条 Action 接入 CI

使用官方统一安装 Action 即可在任意工作流中安装 CLI，并通过 `agore skill` 命令组执行 Skill 生命周期任务：

```yaml
- uses: agore-dev/setup-agore@73c087a316e80061d7a7ab9124117105a34bf3ff # v0.1.0
  with:
    plugins: skill
- run: agore skill lint --strict --changed
```

`agore-skill init` 会生成基于同一 Action 的 `.github/workflows/agore-skill.yml`，可直接使用。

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

> 访问 [skill.agore.dev](https://skill.agore.dev/zh) 查看每个命令的完整 VHS 终端录屏与使用指南。

## 文档与社区

前往官网 **[skill.agore.dev](https://skill.agore.dev/zh)** 了解完整特性介绍、安装方式、5 分钟快速开始与技术文档：

| 文档入口 | 内容说明 |
| --- | --- |
| [快速开始](https://skill.agore.dev/zh/quickstart) | 安装 CLI，5 分钟完成从建仓到快照发布 |
| [CLI 命令参考](https://skill.agore.dev/zh/docs/reference/cli) | 全部 5 个命令的参数选项、默认值与退出码 |
| [Lint 与上下文预算](https://skill.agore.dev/zh/lint) | 读懂 L1/L2/L3 面板、PR `--strict` 门禁、`--fix` 与 SARIF 集成 |
| [打包与发布](https://skill.agore.dev/zh/release) | 使用独立 Git Tag 发布到 GitHub Releases 或 ClawHub |
| [配置参考](https://skill.agore.dev/zh/docs/reference/config) | 完整的 `agore.yaml` 字段、预算阈值、过滤规则与发布器配置 |
| [AI / Agent 文档（`llms.txt`）](https://skill.agore.dev/llms.txt) | 面向 AI Agent 的全站 Markdown 页面索引 |

**社区交流**：[参与贡献](CONTRIBUTING.md) · [安全策略](SECURITY.md) · [问题反馈](https://github.com/agore-dev/agore-skill/issues) · [版本发布](https://github.com/agore-dev/agore-skill/releases) · [X @yufeiminds](https://x.com/yufeiminds) · [agore.dev](https://agore.dev/zh)

**许可证**：[Apache-2.0](LICENSE) © 2026 Agore。
