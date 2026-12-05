# `agore-skill` 工程实现交接规范 (Implementation Handoff Spec)

> **致执行 Agent (`Deepseek-v4.1-flash-1017`) 的核心指令**：
> 1. 本规范是 `agore-skill` 的**唯一事实来源 (Single Source of Truth)**。请严格按照本文档定义的目录结构、Go Struct 签名、CLI 参数、规则算法和阶段顺序逐步实现。
> 2. **严禁自由发挥或增加本文档未定义的配置项、子命令或第三方重度依赖**。
> 3. 每完成一个 Phase，必须执行 `go build ./...` 和 `go test ./...`，确保编译与测试 100% 通过后再进入下一个 Phase。

---

## 1. 项目定位与核心原则

`agore-skill` 是 Agore 生态下的 **Agent Skill 开发生命周期管理工具 (SDLC CLI)**。它与消费端安装工具（如 `npx skills`）严格正交，专注于 Skill 生产端的 **初始化 (`init`)、脚手架 (`create`)、上下文透视 (`inspect`)、静态规范检查 (`lint`)、评测挂载 (`eval`) 与独立版本发布 (`release`)**。

### 核心设计铁律 (Strict Constraints)
1. **六个顶层子命令**：仅实现 `init`、`create`、`inspect`、`lint`、`eval`、`release`。
2. **`SKILL.md` 绝对纯净**：版本唯一事实来源 (SSOT) 是 **Git Tag**。在任何阶段（包括 `release`）**严禁修改或回写 `SKILL.md` 的内容**。
3. **仅支持独立子包版本 (Independent Versioning)**：Tag 格式固定为 `<skill-name>/v<Major>.<Minor>.<Patch>`（如 `diataxis/v1.2.0`）；仅当仓库根目录本身就是唯一 Skill 时，额外兼容 `v<Major>.<Minor>.<Patch>`。
4. **仅保留两类 Publisher**：`bundle`（本地构建 `.zip` 与 `.tar.gz` 归档及 `checksums.txt`）与 `github`（创建 GitHub Release 并上传 `bundle` 产物）。
5. **零配置区分单仓与 Monorepo**：不设 `mode` 字段，统一通过 `skill.paths`（默认 `[".", "skills/*"]`）扫描含 `SKILL.md` 的目录，内部统一作为 `[]SkillTarget` 切片处理。

---

## 2. 技术栈与依赖清单 (`go.mod`)

- **Go 版本**：`go 1.24`（或当前环境安装的最新 Go 1.23+ 版本）
- **Module 名称**：`github.com/agore-dev/agore-skill`
- **指定核心依赖**：
  - CLI 框架与美化执行器：`github.com/spf13/cobra` + `github.com/charmbracelet/fang`
  - 终端交互表单：`github.com/charmbracelet/huh`
  - 终端样式、表格与树组件：`github.com/charmbracelet/lipgloss`（使用内置的 `lipgloss/table` 和 `lipgloss/tree`）
  - 终端组件（进度条等）：`github.com/charmbracelet/bubbles`
  - 结构化日志：`github.com/charmbracelet/log`
  - YAML 解析：`gopkg.in/yaml.v3`

---

## 3. 代码目录与包结构 (Package Layout)

请严格按照以下目录树创建文件，不得随意更改包层级：

```text
agore-skill/
├── cmd/
│   └── agore-skill/
│       └── main.go                 # 唯一入口，调用 fang.Execute(ctx, cli.NewRootCmd())
├── internal/
│   ├── cli/
│   │   ├── root.go                 # RootCmd 定义及全局 Flags (--config, --verbose)
│   │   ├── init.go                 # agore-skill init
│   │   ├── create.go               # agore-skill create
│   │   ├── inspect.go              # agore-skill inspect
│   │   ├── lint.go                 # agore-skill lint
│   │   ├── eval.go                 # agore-skill eval (Passthrough 占位)
│   │   └── release.go              # agore-skill release
│   ├── config/
│   │   ├── config.go               # agore.yaml 模型定义、加载与默认值填充
│   │   └── config_test.go
│   ├── workspace/
│   │   ├── discover.go             # Skill 目录扫描与 git diff (--changed) 过滤
│   │   └── discover_test.go
│   ├── skill/
│   │   ├── parser.go               # SKILL.md 解析 (Frontmatter + Body + 本地文件引用提取)
│   │   ├── templates.go            # embed 3套内置脚手架模板 (minimal, progressive, scripted)
│   │   ├── templates/              # 存放内置模板静态文件
│   │   └── parser_test.go
│   ├── inspect/
│   │   ├── analyzer.go             # Token 估算、行数统计、L1/L2/L3 引用树与孤儿/死链分析
│   │   └── analyzer_test.go
│   ├── lint/
│   │   ├── linter.go               # Linter 执行器与 Diagnostic 结构
│   │   ├── rules.go                # 10 条确定性静态检查规则实现
│   │   └── rules_test.go
│   ├── release/
│   │   ├── tag.go                  # <skill>/vX.Y.Z Tag 解析与路径级 git log changelog 生成
│   │   ├── bundle.go               # Sanitize 过滤 + .zip / .tar.gz / checksums.txt 打包
│   │   ├── github.go               # GitHub Release 发布器 (调用 gh CLI 或 GitHub REST API)
│   │   └── release_test.go
│   └── ui/
│       ├── theme.go                # Lipgloss 调色板与通用样式
│       └── render.go               # Inspect 报告、Lint 表格、进度条渲染函数
├── HANDOFF.md
└── go.mod
```

---

## 4. `agore.yaml` 配置文件规范与 Go 数据结构

`agore` 是母域，`skill` 是子域。解析 `agore.yaml` 时，**必须允许存在其他未知的顶层子域字段（如未来的 `eval:`）而不报错**。

### 4.1 标准 `agore.yaml` 示例

```yaml
version: 1

project:
  name: my-skills
  repository: https://github.com/agore-dev/my-skills

workspace:
  base: main

skill:
  paths:
    - "."
    - "skills/*"

  lint:
    strict: false
    ignore: []
    budgets:
      description_max_tokens: 120
      body_max_tokens: 2500
      body_max_lines: 300

  release:
    exclude:
      - "evals/**"
      - "tests/**"
      - "**/*_test.*"
    publishers:
      - type: bundle
      - type: github
```

### 4.2 `internal/config/config.go` 精确结构定义

```go
package config

type Config struct {
	Version   int             `yaml:"version"`
	Project   ProjectConfig   `yaml:"project"`
	Workspace WorkspaceConfig `yaml:"workspace"`
	Skill     SkillConfig     `yaml:"skill"`
}

type ProjectConfig struct {
	Name       string `yaml:"name"`
	Repository string `yaml:"repository"`
}

type WorkspaceConfig struct {
	Base string `yaml:"base"` // 默认值: "main"
}

type SkillConfig struct {
	Paths   []string      `yaml:"paths"`   // 默认值: []string{".", "skills/*"}
	Lint    LintConfig    `yaml:"lint"`
	Release ReleaseConfig `yaml:"release"`
}

type LintConfig struct {
	Strict  bool         `yaml:"strict"`  // 默认值: false
	Ignore  []string     `yaml:"ignore"`  // 默认值: []string{}
	Budgets BudgetConfig `yaml:"budgets"`
}

type BudgetConfig struct {
	DescriptionMaxTokens int `yaml:"description_max_tokens"` // 默认值: 120
	BodyMaxTokens        int `yaml:"body_max_tokens"`        // 默认值: 2500
	BodyMaxLines         int `yaml:"body_max_lines"`         // 默认值: 300
}

type ReleaseConfig struct {
	Exclude    []string          `yaml:"exclude"`    // 默认值: []string{"evals/**", "tests/**", "**/*_test.*"}
	Publishers []PublisherConfig `yaml:"publishers"` // 默认值: [{Type: "bundle"}, {Type: "github"}]
}

type PublisherConfig struct {
	Type string `yaml:"type"` // 仅允许 "bundle" 或 "github"
}
```

> **容错要求**：如果当前目录没有 `agore.yaml`，除 `release` 外，`inspect` 和 `lint` 命令必须能使用内置默认配置直接运行（Zero-config 可用）。

---

## 5. 核心核心模块详细算法规范

### 5.1 `internal/skill/parser.go`：`SKILL.md` 解析与引用提取

1. **Frontmatter 提取**：
   - `SKILL.md` 必须以 `---\n`（或 `---\r\n`）开头，找到第二个 `\n---\n` 分割出 YAML Frontmatter 和 Markdown Body。
   - Frontmatter 结构体定义：
     ```go
     type Frontmatter struct {
         Name          string            `yaml:"name"`
         Description   string            `yaml:"description"`
         License       string            `yaml:"license,omitempty"`
         Compatibility string            `yaml:"compatibility,omitempty"`
         AllowedTools  string            `yaml:"allowed-tools,omitempty"`
         Metadata      map[string]string `yaml:"metadata,omitempty"`
     }
     ```
2. **本地文件引用提取 (`ExtractReferences`)**：
   - 从 Markdown Body 中提取两类指向当前 Skill 目录内部的相对路径：
     - 标准 Markdown 链接：`\[[^\]]*\]\(([^)#\s]+)`（忽略 `http://`, `https://`, `mailto:`, `#` 开头的链接）。
     - 显式子目录路径引用：正则匹配 `(?:^|[\s` + "`" + `"'(\[])((?:references|scripts|assets)/[a-zA-Z0-9._/-]+)`。
   - 对提取出的相对路径进行 `filepath.Clean` 去重，记录在 `Skill.References []string` 中。

### 5.2 `internal/inspect/analyzer.go`：Token 估算与 L1/L2/L3 分析

1. **确定性离线 Token 估算器 (`EstimateTokens(text string) int`)**：
   - 为保持零外部词表文件下载依赖、微秒级速度且兼顾中英文：
   - 遍历 `text` 的 rune：
     - ASCII 字符（`r <= 127`）：累计 ASCII 字节数 `asciiBytes++`
     - 非 ASCII 字符（CJK 等，`r > 127`）：累计 `nonASCIICount++`
   - 计算公式：`tokens = (asciiBytes + 3) / 4 + int(float64(nonASCIICount) * 1.5)`（若文本非空且结果为 0，返回 1）。
2. **分析报告结构 (`Report`)**：
   ```go
   type FileStat struct {
       RelPath      string `json:"rel_path"`
       Category     string `json:"category"` // "references" | "scripts" | "assets" | "other"
       Tokens       int    `json:"tokens"`
       Lines        int    `json:"lines"`
       Bytes        int64  `json:"bytes"`
       Referenced   bool   `json:"referenced"`   // 是否在 SKILL.md 中被引用
       Exists       bool   `json:"exists"`       // 被引用但文件不存在时为 false (死链)
       Executable   bool   `json:"executable"`   // mode & 0111 != 0
       HasShebang   bool   `json:"has_shebang"`  // 首行以 #! 开头
   }

   type Report struct {
       SkillName         string     `json:"skill_name"`
       SkillDir          string     `json:"skill_dir"`
       L1Tokens          int        `json:"l1_tokens"`          // name + description 的 tokens
       L2Tokens          int        `json:"l2_tokens"`          // SKILL.md Body 的 tokens
       L2Lines           int        `json:"l2_lines"`           // SKILL.md Body 的行数
       L3TotalTokens     int        `json:"l3_total_tokens"`    // 所有附属文本文件总 tokens
       Files             []FileStat `json:"files"`              // 目录内扫描到的文件及死链
       BrokenRefs        []string   `json:"broken_refs"`        // 死链列表
       OrphanFiles       []string   `json:"orphan_files"`       // 孤儿文件列表 (存在于 references/ 或 scripts/ 但未被引用)
   }
   ```

### 5.3 `internal/lint/rules.go`：10 条确定性静态规则清单

`Linter` 接收 `*skill.Skill`、`*inspect.Report` 与 `config.LintConfig`（内含 `Budgets`），依次运行以下 10 条规则（若规则 ID 在 `cfg.Ignore` 中则跳过）：

| Rule ID | 级别 | 触发条件 (精确逻辑) | 错误消息模板 |
| :--- | :--- | :--- | :--- |
| `SPEC-001` | `Error` | `SKILL.md` 不存在，或未包含合法的 `---` YAML Frontmatter，或 YAML 解析失败 | `SKILL.md must start with a valid YAML frontmatter block delimited by ---` |
| `SPEC-002` | `Error` | `name` 为空、长度 > 64、不匹配 `^[a-z0-9]+(-[a-z0-9]+)*$`，或者 `name != filepath.Base(absSkillDir)` | `frontmatter name %q must be kebab-case (1-64 chars) and match directory name %q` |
| `SPEC-003` | `Error` | `description` 去除首尾空白后为空，或 `len(description) > 1024`，或 `len(compatibility) > 500` | `description must be 1-1024 chars (got %d); compatibility must be <= 500 chars` |
| `LAYOUT-001`| `Error` | Skill 目录相对于仓库根目录的层级不是 `.`（根目录本身），也不是 `<dir>/<skill-name>`（最多允许两级深度，兼容 `skills.sh` 发现规范） | `skill directory %q is nested too deeply for skills.sh discovery (use root or skills/<name>)` |
| `TRIG-001` | `Warning`| `len(strings.TrimSpace(description)) < 40`，或小写化后不包含以下任一触发提示词：`use when`, `use this`, `trigger`, `when the user`, `when working`, `applies when`, `for `, `适用于`, `当` | `description should clearly state trigger conditions (e.g., "Use when...") and be at least 40 chars` |
| `CTX-001` | `Warning`| `report.L1Tokens > budgets.DescriptionMaxTokens` 或 `report.L2Tokens > budgets.BodyMaxTokens` 或 `report.L2Lines > budgets.BodyMaxLines` | `context budget exceeded: L1=%d/%d tokens, L2=%d/%d tokens (%d/%d lines)` |
| `CTX-002` | `Error` | `len(report.BrokenRefs) > 0`（对每个死链输出一条 Diagnostic） | `referenced file %q does not exist in skill directory` |
| `CTX-003` | `Warning`| `len(report.OrphanFiles) > 0`（对 `references/` 或 `scripts/` 下每个未在 `SKILL.md` 中引用的文件输出一条 Diagnostic） | `file %q is never referenced in SKILL.md (progressive disclosure orphan)` |
| `SEC-001` | `Error` | 扫描 `SKILL.md` 及附属文本文件，匹配硬编码凭据正则 `(sk-[a-zA-Z0-9]{20,}|ghp_[a-zA-Z0-9]{36}|AKIA[0-9A-Z]{16})` 或本地绝对路径 `(/Users/[a-zA-Z0-9._-]+|/home/[a-zA-Z0-9._-]+|[A-Z]:\\Users\\)` | `potential hardcoded secret or local absolute path detected in %s: %s` |
| `SEC-002` | `Warning`| `scripts/` 目录下的文件不具备可执行权限 (`mode & 0111 == 0`) 或首行不以 `#!` 开头 | `script %q should have executable permissions (+x) and a #! shebang line` |

---

## 6. 六大 CLI 子命令行为规范

### 6.1 `agore-skill init`
- **Flags**：`--yes` / `-y`（跳过交互直接生成）。
- **逻辑**：
  1. 若 `agore.yaml` 已存在且未传 `--force`，提示已存在并退出。
  2. 自动检测当前目录名称作为默认 `project.name`，执行 `git remote get-url origin` 获取默认 `project.repository`。
  3. 若在终端交互模式且未传 `--yes`，使用 `huh.NewForm` 让用户确认 `project.name`、`project.repository` 和 `workspace.base`（默认 `main`）。
  4. 写入格式工整的 `agore.yaml`。

### 6.2 `agore-skill create [name]`
- **Flags**：
  - `--template` / `-t`：可选值 `progressive`（默认）、`minimal`、`scripted`。
  - `--description` / `-d`：Skill 描述（非交互模式必填，交互模式通过 `huh` 表单收集）。
  - `--dir`：覆盖输出父目录（默认自动根据 `agore.yaml` 的 `skill.paths` 判断：若含 `skills/*` 则生成在 `skills/<name>`，否则生成在 `<name>`）。
- **交互逻辑**：
  - 若未提供 `name` 或 `--description` 且处于 TTY 环境，启动 `huh.NewForm`：
    1. 输入 `Skill Name`（带 `huh.Validate` 校验 kebab-case）。
    2. 输入 `What does this skill do?`（核心功能描述）。
    3. 输入 `When should the agent trigger this skill?`（自动拼接为 `Use when ...` 到 `description` 中）。
    4. 选择 `Template`（`progressive` / `scripted` / `minimal`）。
- **生成的模板内容要求**：
  - `minimal`：仅生成 `SKILL.md`。
  - `progressive`：生成 `SKILL.md` + `references/guide.md`，且 `SKILL.md` 正文中必须包含指向 `[references/guide.md](references/guide.md)` 的标准 Markdown 引用（确保生成出来的模板直接运行 `agore-skill lint` 是 **0 Error, 0 Warning**！）。
  - `scripted`：生成 `SKILL.md` + `references/guide.md` + `scripts/run.sh`（内容以 `#!/usr/bin/env sh` 开头，写入文件时赋予 `0755` 权限，且在 `SKILL.md` 中引用二者，确保 `agore-skill lint` **0 Error, 0 Warning**！）。

### 6.3 `agore-skill inspect [target...]`
- **Flags**：
  - `--changed`：仅检查相对于 `workspace.base` 有 Git 变更的 Skill。
  - `--json`：输出 JSON 数组格式的 `[]inspect.Report`。
- **渲染要求（非 `--json` 时）**：
  - 使用 `lipgloss` 渲染每个 Skill 的面板：
    - 标题行：Skill 名称与相对路径。
    - L1 Metadata 预算行：显示 `L1 Metadata: <tokens> / <max> tokens` 及 `bubbles/progress` 进度条（读取 `cfg.Skill.Lint.Budgets.DescriptionMaxTokens` 作为参考上限）。
    - L2 Body 预算行：显示 `L2 Body: <tokens> / <max> tokens (<lines> / <max_lines> lines)` 及进度条。
    - L3 Progressive Disclosure Tree：使用 `lipgloss/tree` 渲染 `SKILL.md` 引用的 `references/*`、`scripts/*`、`assets/*`，在节点旁标注 `(XX tokens)`；孤儿文件单独标记 `[ORPHAN]`，死链标记 `[MISSING]`。

### 6.4 `agore-skill lint [target...]`
- **Flags**：
  - `--changed`：仅检查相对于 `workspace.base` 有 Git 变更的 Skill。
  - `--strict`：覆盖 `agore.yaml` 中的 `strict: true`，只要有 `Warning` 或 `Error` 即返回退出码 `1`。
  - `--json`：输出 JSON 格式诊断结果。
- **退出码**：
  - 存在任何 `Error`（或 `--strict` 下存在 `Warning`）时，`os.Exit(1)`；否则返回 `0`。

### 6.5 `agore-skill eval [args...]`
- **行为**：
  - 查找系统 `PATH` 中是否存在 `agore-eval` 可执行文件。
  - 若存在，将当前命令行参数原样透传执行 `exec.CommandContext(ctx, "agore-eval", args...)` 并接管 `Stdin/Stdout/Stderr`。
  - 若不存在，使用 `lipgloss` 打印友好提示：`agore-eval binary not found in PATH. The evaluation engine is distributed separately and will be linked in a future release.` 并以退出码 `0` 正常返回。

### 6.6 `agore-skill release`
- **Flags**：
  - `--tag <tag>`：显式指定要发布的独立 Tag（如 `diataxis/v1.2.0`）；若不传，自动执行 `git describe --tags --exact-match HEAD` 获取当前 HEAD 上的 Tag。
  - `--skill <name>`：与 `--snapshot` 配合使用，指定本地试跑打包哪个 Skill。
  - `--snapshot`：本地快照试跑模式（不要求 Git tag、不要求 Git working tree clean、不触发 `github` 上传，仅在 `dist/` 下生成 `v0.0.0-snapshot` 的 bundle 产物）。
  - `--clean`：打包前清空 `dist/` 目录。
- **Tag 解析规则 (`ParseReleaseTag`)**：
  1. 格式 A（标准独立 Tag）：`<skill-name>/v<SemVer>`（如 `diataxis/v1.2.0`） -> 解析出 `SkillName = "diataxis"`, `Version = "v1.2.0"`。
  2. 格式 B（单 Skill 根仓库兼容）：`v<SemVer>`（如 `v1.2.0`） -> 仅当工作区只有 1 个 Skill 时合法，绑定到该唯一 Skill。
  3. 严禁修改目标 Skill 的 `SKILL.md`。
- **Bundle 打包流程 (`internal/release/bundle.go`)**：
  1. 定位目标 Skill 目录，先对该 Skill 运行一次 `lint`（若存在 `Error` 则中止发布）。
  2. 在 `dist/` 目录下创建归档文件：
     - `dist/<skill-name>_<version>.zip`
     - `dist/<skill-name>_<version>.tar.gz`
     - 归档内部的顶层目录必须为 `<skill-name>/`（即解压后是 `<skill-name>/SKILL.md` 等），且自动跳过匹配 `cfg.Skill.Release.Exclude`（如 `evals/**`, `tests/**`）的文件。
  3. 计算上述归档文件的 SHA256，写入 `dist/<skill-name>_<version>_checksums.txt`。
  4. 生成路径级 Changelog `dist/<skill-name>_<version>_CHANGELOG.md`：
     - 查找该 Skill 的上一个 Tag（`git tag --list "<skill-name>/v*" --sort=-v:refname`）。
     - 执行 `git log <prev-tag>..<curr-tag> --oneline -- <skill-rel-path>`，仅提取该 Skill 目录下的提交记录，并在顶部附上 `skills.sh` 安装说明：
       ```markdown
       ## Install via skills.sh
       ```bash
       npx skills add <owner>/<repo>@<tag> --skill <skill-name>
       ```
       ```
- **GitHub Publisher (`internal/release/github.go`)**：
  - 在非 `--snapshot` 模式下，若 `publishers` 包含 `github`：
  - 优先支持调用本地已认证的 `gh release create <tag> <files...> --title "<skill-name> <version>" --notes-file <changelog>`（若環境に存在 `gh` CLI）；或者当存在 `GITHUB_TOKEN` 环境变量时直接调用 GitHub REST API 创建 Release 并上传 Asset。

---

## 7. 分阶段执行计划 (Phased Execution Plan)

请严格按以下 5 个阶段顺序编码与验证：

### Phase 1: 初始化 Go Module、Config 与 Workspace 发现引擎
1. 执行 `go mod init github.com/agore-dev/agore-skill`。
2. 实现 `internal/config/config.go` 及单元测试 `config_test.go`（测试默认值填充、自定义 `agore.yaml` 解析、以及忽略未知的顶层 `eval:` 字段）。
3. 实现 `internal/workspace/discover.go` 及单元测试 `discover_test.go`（测试单仓 `.`、多技能仓 `skills/*` 扫描，以及 `git diff --name-only <base>...HEAD` 映射到变更 Skill 的逻辑）。
4. **验证**：运行 `go test ./internal/config/... ./internal/workspace/...` 必须通过。

### Phase 2: `SKILL.md` 解析器与内置脚手架模板
1. 实现 `internal/skill/parser.go` 及单元测试 `parser_test.go`（测试 Frontmatter 解析、Body 行数统计、Markdown 链接与 `references/`、`scripts/`、`assets/` 路径提取）。
2. 在 `internal/skill/templates/` 下创建 `minimal`、`progressive`、`scripted` 三套模板文件，并通过 `//go:embed` 在 `internal/skill/templates.go` 中暴露渲染函数。
3. **验证**：运行 `go test ./internal/skill/...` 必须通过。

### Phase 3: Inspect 分析引擎与 Lint 10 条规则引擎
1. 实现 `internal/inspect/analyzer.go` 及 `analyzer_test.go`（验证 Token 估算、死链检测 `BrokenRefs`、孤儿文件检测 `OrphanFiles`、脚本可执行位与 Shebang 检测）。
2. 实现 `internal/lint/linter.go`、`internal/lint/rules.go` 及 `rules_test.go`（为 `SPEC-001` 到 `SEC-002` 共 10 条规则编写表驱动测试 Table-Driven Tests，并且测试 `templates.go` 渲染出的 3 套模板在 Linter 下均为 0 Error & 0 Warning）。
3. **验证**：运行 `go test ./internal/inspect/... ./internal/lint/...` 必须通过。

### Phase 4: Release 引擎 (Tag 解析、Bundle 打包与 GitHub 发布)
1. 实现 `internal/release/tag.go`、`bundle.go`、`github.go` 及 `release_test.go`。
2. 在 `release_test.go` 中测试：
   - `<skill>/v1.2.0` Tag 解析；
   - `bundle` 打包时是否正确排除了 `evals/**` 和 `tests/**`，且未修改 `SKILL.md`；
   - 生成的 `.zip`、`.tar.gz` 和 `_checksums.txt` 是否完整。
3. **验证**：运行 `go test ./internal/release/...` 必须通过。

### Phase 5: Charm UI 渲染层与 CLI 六大子命令组装
1. 拉取 Charm 依赖（`fang`, `cobra`, `huh`, `lipgloss`, `bubbles`, `log`）。
2. 实现 `internal/ui/theme.go` 与 `render.go`。
3. 实现 `internal/cli/` 下的 `root.go` 及 6 个子命令文件，以及 `cmd/agore-skill/main.go`。
4. **终局端到端验证 (E2E Smoke Test)**：
   - 编译二进制：`go build -o bin/agore-skill ./cmd/agore-skill`
   - 在临时目录依次运行：
     - `./bin/agore-skill --help`
     - `./bin/agore-skill init --yes`
     - `./bin/agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."`
     - `./bin/agore-skill inspect`
     - `./bin/agore-skill lint --strict`
     - `./bin/agore-skill release --skill demo-skill --snapshot --clean`
   - 确保每条命令输出美观、退出码为 `0`，且 `go test ./...` 全部通过。
