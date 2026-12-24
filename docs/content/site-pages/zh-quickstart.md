# 快速开始 · 五分钟跑通第一个可发布 Skill

> 单二进制安装，支持从零脚手架新建或零配置接入已有 Monorepo，一气呵成完成检查与快照发布。

## 安装 CLI

```bash
brew install agore-dev/tap/agore-skill   # Homebrew（推荐）
agore-skill --version                     # 验证安装
```

源码构建：`git clone https://github.com/agore-dev/agore-skill.git && cd agore-skill && mise install && mise run build`，然后把 `bin/` 加入 `PATH`。

## 从零新建

三套内置模板：minimal（仅 `SKILL.md`）、progressive（默认，增加 `references/guide.md`）、scripted（再增加 `scripts/run.sh`），开箱通过全部十条 Lint 规则。

```bash
mkdir demo-repo && cd demo-repo && git init -b main
agore-skill init --yes
agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."
agore-skill inspect
agore-skill lint --strict
agore-skill release --skill demo-skill --snapshot --clean
```

## 接入已有仓库 / Monorepo

没有 `mode` 字段：匹配 `skill.paths`（默认 `[".", "skills/*"]`）且直接包含 `SKILL.md` 或 `skill.md` 的目录就是一个 Skill。在仓库根目录运行 `agore-skill init --yes` 自动探测并写入 `agore.yaml`，不干扰现有代码。支持按名称或路径精准指定目标（`agore-skill inspect alpha`），PR 流水线用 `--changed` 只检查本次改动的 Skill。

## 接入 Agore Eval 评测

评测由独立分发的 `agore-eval` CLI 提供（`brew install agore-dev/tap/agore-eval`），见 <https://eval.agore.dev/zh>。

下一步：[Lint](https://skill.agore.dev/zh/lint.md) · [Release](https://skill.agore.dev/zh/release.md) · [文档总览](https://skill.agore.dev/zh/docs.md)
