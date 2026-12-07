# `agore-skill` MVP 闭环优化交接规范 (Phase 2 Handoff Spec)

> **致执行 Agent (`Deepseek-v4.1-flash-1017`) 的核心指令**：
> 1. 本文档已替换上一版初建规范，是当前 **MVP 闭环打磨阶段的唯一事实来源 (SSOT)**。
> 2. 当前代码库已完成基础框架搭建（单测覆盖率 ~93%）。请在现有代码基础上，严格按本文档的 **8 个优化模块** 进行增量重构与测试补齐。
> 3. **质量红线**：所有改动完成后，必须确保 `go test -race ./...`、`sh scripts/coverage.sh`（覆盖率 >= 90.0%）、`golangci-lint run ./...`、`sh scripts/e2e.sh` 全部通过。
> 4. **Git 提交禁令**：**请绝对不要将 `HANDOFF.md` 包含在新的 Git Commit 中**（若需要提交代码，请先恢复或移除 `HANDOFF.md` 的改动）。

---

## 1. 优化总览 (8 大 MVP 闭环任务)

| 编号 | 模块 | 改动文件 | 核心目标 |
| :--- | :--- | :--- | :--- |
| **M1** | CLI 版本与补全激活 | `cmd/agore-skill/main.go`, `.goreleaser.yaml` | 启用 `fang` 的 `--version` 与 `completion`，并在 GoReleaser 中注入 `main.version` |
| **M2** | `skill.exclude` 配置提权 | `internal/config/config.go` | 将 `exclude` 提升至 `skill.exclude`（兼容旧 `skill.release.exclude`），统一服务于 `inspect`、`lint`、`release` |
| **M3** | 双层文件过滤漏斗 (`.gitignore` + `exclude`) | `internal/inspect/analyzer.go`, `internal/release/bundle.go` | 自动读取 `.gitignore` + 屏蔽隐藏文件 (`.*`)、`dist/`、`agore.yaml` + 应用 `skill.exclude`，实现“所检即所发” |
| **M4** | 引用解析修复、多跳 BFS 引用图与二进制分流 | `internal/skill/parser.go`, `internal/inspect/analyzer.go`, `internal/lint/rules.go`, `internal/ui/render.go` | 支持 `./` 前缀与句尾标点剥离；支持 `references/*.md` 传递引用 BFS 遍历；二进制文件免计 Token 与免跑 `SEC-001` |
| **M5** | Frontmatter 未知字段严格拦截 | `internal/skill/parser.go`, `internal/lint/rules.go` | 检测 YAML Frontmatter 中非 `agentskills.io` 标准的未知顶层字段（如拼错的 `allowed_tools`），在 `SPEC-001` 报错 |
| **M6** | 版本 SSOT 可观测性 (`inspect`) | `internal/inspect/analyzer.go`, `internal/ui/render.go`, `internal/cli/inspect.go` | 在 `inspect` 报告与 UI 卡片标题栏展示每个 Skill 的最新 Git Tag 版本号及未发布 Commit 数量 |
| **M7** | `init` 全生命周期初始化 (含 `.gitignore` 与 CI/CD) | `internal/cli/init.go` | `init` 默认智能探测路径、确保 `.gitignore` 含 `dist/`，并生成 `.github/workflows/agore-skill.yml`（支持 `--no-ci` 跳过） |
| **M8** | `--changed` 工作区感知与多 Tag 发版修复 | `internal/workspace/discover.go`, `internal/cli/root.go`, `internal/cli/release.go` | `--changed` 涵盖未提交的本地修改；`release` 支持 `GITHUB_REF_NAME` 及同 Commit 多 Tag (`git tag --points-at HEAD`) |

---

## 2. 各模块精确实现规范

### M1: 激活 `--version` 与 Shell 自动补全

1. **`cmd/agore-skill/main.go`**：
   - 定义包级变量：`var version = "dev"`。
   - 将 `fang.Execute` 调用改为：
     ```go
     if err := fang.Execute(context.Background(), command, fang.WithVersion(version)); err != nil {
         return 1
     }
     ```
   - 移除 `fang.WithoutCompletions()` 和 `fang.WithoutVersion()`。
2. **`.goreleaser.yaml`**：
   - 将 `builds[0].ldflags` 更新为：
     ```yaml
     ldflags:
       - -s -w -X main.version={{.Version}}
     ```

---

### M2: `skill.exclude` 配置提权与向后兼容 (`internal/config/config.go`)

1. 在 `SkillConfig` 中新增 `Exclude []string` 字段：
   ```go
   type SkillConfig struct {
       Paths   []string      `yaml:"paths"`
       Exclude []string      `yaml:"exclude"`
       Lint    LintConfig    `yaml:"lint"`
       Release ReleaseConfig `yaml:"release"`
   }
   ```
2. `ReleaseConfig.Exclude` 标记为 `yaml:"exclude,omitempty"`（保留以向后兼容已有的 `agore.yaml`）：
   ```go
   type ReleaseConfig struct {
       Exclude    []string          `yaml:"exclude,omitempty"`
       Publishers []PublisherConfig `yaml:"publishers"`
   }
   ```
3. 在 `Default()` 中，将默认排除列表 `[]string{"evals/**", "tests/**", "**/*_test.*"}` 设置在 `Skill.Exclude` 上（`Skill.Release.Exclude` 置为 `nil`）。
4. 在 `applyDefaults(cfg *Config)` 中：
   - 若 `len(cfg.Skill.Exclude) == 0` 且 `len(cfg.Skill.Release.Exclude) > 0`，将 `cfg.Skill.Release.Exclude` 复制给 `cfg.Skill.Exclude`。
   - 若二者均为空，填充默认 `[]string{"evals/**", "tests/**", "**/*_test.*"}`。
   - 新增辅助方法 `(s SkillConfig) EffectiveExclude() []string`：合并 `s.Exclude` 与 `s.Release.Exclude` 并去重返回。

---

### M3: 双层文件过滤漏斗 (`.gitignore` + `skill.exclude`)

在 `internal/inspect` 与 `internal/release` 中统一文件过滤标准：

1. **第一层：内置系统排除与 `.gitignore` 解析**：
   - **始终排除的文件/目录**：
     - 任何名称以 `.` 开头的隐藏文件或隐藏目录（如 `.git`, `.DS_Store`, `.github`, `.env`）。
     - 仓库根目录下的 `dist` 目录（`dist/`）以及 `agore.yaml` 配置文件本身。
   - **`.gitignore` 读取与匹配**：
     - 读取 workspace root (`<root>/.gitignore`) 和 skill directory (`<skillDir>/.gitignore`)（若存在）。
     - 解析非空且不以 `#` 开头的行（忽略 `!` 否定规则之外的注释行）：
       - 去除首尾空白；
       - 若规则以 `/` 结尾（如 `dist/`、`node_modules/`），匹配该名称的目录及其下所有文件（即 `<dir>` 与 `<dir>/**`）；
       - 若规则不含 `/`（如 `*.log`、`*.tmp`、`.DS_Store`），既匹配顶层 `<pattern>` 也匹配任意子目录 `**/<pattern>`；
       - 若规则含 `/`（如 `build/out.txt`），去掉前导 `/` 后按相对路径 glob 匹配。
2. **第二层：领域排除 (`skill.exclude`)**：
   - 使用现有的 `MatchExclude(relPath, excludePatterns)` 过滤匹配 `cfg.Skill.EffectiveExclude()` 的文件（如 `evals/**`, `tests/**`, `**/*_test.*`）。
3. **在 `inspect.Analyze` 中应用**：
   - 新增 `type Options struct { Root string; Exclude []string }` 及函数 `AnalyzeWithOptions(s *skill.Skill, opts Options) (*Report, error)`。
   - 原 `Analyze(s *skill.Skill) (*Report, error)` 直接调用 `AnalyzeWithOptions(s, Options{Root: s.Root, Exclude: config.Default().Skill.Exclude})`（保持所有现有单元测试零破坏兼容！）。
   - 在 `internal/cli/inspect.go`、`internal/cli/lint.go` 和 `internal/release/bundle.go` 中调用 `AnalyzeWithOptions(s, inspect.Options{Root: root, Exclude: cfg.Skill.EffectiveExclude()})`。

---

### M4: 引用解析修复、多跳 BFS 引用图与二进制资产分流

#### 4.1 修复 `ExtractReferences` (`internal/skill/parser.go`)
1. 支持可选的 `./` 前缀：
   ```go
   explicitRefRe = regexp.MustCompile("(?:^|[\\s`\"'(\\[])((?:\\./)?(?:references|scripts|assets)/[a-zA-Z0-9._/-]+)")
   ```
2. 在 `add(candidate string)` 中清理路径前，剥离英文句尾标点符号：
   ```go
   candidate = strings.TrimRight(candidate, ".,;:!?")
   ```
   这样当 `SKILL.md` 正文出现 `Read references/guide.md.` 或 ``Run `./scripts/run.sh`.`` 时，均能精确提取为 `references/guide.md` 和 `scripts/run.sh`。

#### 4.2 多跳渐进式披露引用可达性图 (BFS) (`internal/inspect/analyzer.go`)
1. 在 `AnalyzeWithOptions` 中，不仅标记 `SKILL.md` 直接引用的文件，还要从 `s.References` 出发做 **宽度优先搜索 (BFS)**：
   - 维护队列 `queue := append([]string(nil), s.References...)` 和集合 `referenced := make(map[string]struct{})`。
   - 当出队路径 `ref` 存在于磁盘且位于 `references/` 目录下、并且是文本 Markdown 文件（`strings.HasSuffix(strings.ToLower(ref), ".md")`）时：
     - 读取该文件内容，调用 `skill.ExtractReferences(content)` 提取二级引用 `subRefs`。
     - 同时提取该 Markdown 文件中的相对链接（若链接不以 `references/`、`scripts/`、`assets/` 开头，则相对于当前 `path.Dir(ref)` 解析并 `path.Clean`，只要不越出 Skill 根目录即视为有效引用）。
     - 将新发现的引用加入 `referenced` 与 `queue`（通过 visited 集合防止循环引用死循环）。
   - 若任何可达引用在磁盘上不存在（且未被 `.gitignore` / `exclude` 排除），将其加入 `report.BrokenRefs`。

#### 4.3 二进制文件检测与分流 (`internal/inspect/analyzer.go`, `internal/lint/rules.go`, `internal/ui/render.go`)
1. 在 `inspect.FileStat` 中新增字段：
   ```go
   Binary bool `json:"binary,omitempty"`
   ```
2. **判定函数 `isBinaryData(data []byte) bool`**：
   - 取前 512 字节（`sample := data`；若 `len(sample) > 512` 则 `sample = sample[:512]`），若 `bytes.IndexByte(sample, 0) >= 0` 则返回 `true`。
3. **当 `isBinary == true` 时**：
   - `fileStat.Binary = true`
   - `fileStat.Tokens = 0`，`fileStat.Lines = 0`（**不计入 `report.L3TotalTokens`**）。
   - 在 `internal/lint/rules.go` 的 `ruleSec001` 中：跳过 `file.Binary == true` 的文件，不对二进制文件运行正则扫密。
   - 在 `internal/ui/render.go` 的 `renderTreeLeaf` 中：若 `file.Binary` 为 `true`，显示为 `fmt.Sprintf("%s (%d B, binary)", label, file.Bytes)` 而非 `(%d tokens)`。

---

### M5: Frontmatter 未知顶层字段严格校验 (`internal/skill/parser.go` & `internal/lint/rules.go`)

1. 在 `internal/skill/parser.go` 的 `Skill` 结构体中新增字段：
   ```go
   UnknownFields []string
   ```
2. 在 `ParseContent` 解析 `header` 时，除了 `yaml.Unmarshal([]byte(header), &s.Frontmatter)` 之外，再将其解析到 `rawMap := make(map[string]any)`：
   - 允许的标准顶层键集合（对齐 `agentskills.io` 规范）：
     `name`, `description`, `license`, `compatibility`, `allowed-tools`, `metadata`。
   - 任何不在上述 6 个键中的顶层键，收集到 `s.UnknownFields` 并调用 `sort.Strings(s.UnknownFields)`。
3. 在 `internal/lint/rules.go` 的 `ruleSpec001` 中：
   - 若 `c.skill.HasFrontmatter && len(c.skill.UnknownFields) > 0`，返回一条 `SPEC-001` (`SeverityError`) 诊断：
     ```go
     fmt.Sprintf("unknown frontmatter field(s) %s (allowed: name, description, license, compatibility, allowed-tools, metadata)", strings.Join(c.skill.UnknownFields, ", "))
     ```

---

### M6: 版本 SSOT 可观测性 (`internal/inspect/analyzer.go` & `internal/ui/render.go`)

1. 在 `inspect.Report` 中新增两个字段：
   ```go
   LatestVersion     string `json:"latest_version,omitempty"`
   UnreleasedCommits int    `json:"unreleased_commits,omitempty"`
   ```
2. 在 `AnalyzeWithOptions`（或 `internal/cli/inspect.go` 的 `analyzeTarget`）中，当 `root != ""` 时填充版本状态：
   - 查询该 Skill 的最新 Git Tag：
     - 优先查找 `<skill-name>/v*`（按 `git -C <root> tag --list "<skill-name>/v*" --sort=-v:refname` 取第一个合法 SemVer Tag，提取 `Version` 如 `v1.2.0`）。
     - 若未找到且 `s.RelPath == "."`（单 Skill 根仓库），回退查找 `v*`（取第一个合法的纯 SemVer Tag `vX.Y.Z`）。
   - 若找到了最新 Tag `latestTag`：
     - 设置 `report.LatestVersion = parsedVersion`（如 `"v1.2.0"`）。
     - 统计自 `latestTag` 以来在该 Skill 目录 (`s.RelPath`) 下的 Commit 数量：`git -C <root> log <latestTag>..HEAD --oneline -- <relPath>` 的非空行数，赋给 `report.UnreleasedCommits`。
3. 在 `internal/ui/render.go` 的 `renderReport` 标题行渲染版本徽章：
   - 若 `report.LatestVersion == ""`：附加 `MutedStyle.Render("  [unreleased]")`
   - 若 `report.LatestVersion != ""` 且 `report.UnreleasedCommits == 0`：附加 `SuccessStyle.Render("  [" + report.LatestVersion + "]")`
   - 若 `report.LatestVersion != ""` 且 `report.UnreleasedCommits > 0`：附加 `WarningStyle.Render(fmt.Sprintf("  [%s · +%d unreleased]", report.LatestVersion, report.UnreleasedCommits))`

---

### M7: `agore-skill init` 全生命周期初始化 (含 `.gitignore` 与 CI/CD)

1. **`internal/cli/init.go` 新增 Flag**：
   - `cmd.Flags().BoolVar(&opts.NoCI, "no-ci", false, "skip generating the GitHub Actions workflow")`
2. **智能路径探测 (`detectSkillPaths(workdir string) []string`)**：
   - 检查 `workdir` 下是否存在根目录 `SKILL.md`，以及 `skills/*/SKILL.md`：
     - 若存在 `skills/*/SKILL.md`（或存在 `skills/` 目录）且根目录**不存在** `SKILL.md`，则生成的 `cfg.Skill.Paths = []string{"skills/*"}`。
     - 若根目录存在 `SKILL.md` 且不存在 `skills/` 目录，则 `cfg.Skill.Paths = []string{"."}`。
     - 否则保持默认 `[]string{".", "skills/*"}`。
3. **自动维护 `.gitignore` (`ensureGitignore(workdir string) error`)**：
   - 检查 `<workdir>/.gitignore`：
     - 若文件不存在，创建并写入 `"dist/\n.DS_Store\n"`。
     - 若文件已存在，读取内容检查是否已包含 `"dist"` 或 `"dist/"` 行；若未包含，在末尾安全追加 `"dist/\n"`。
4. **默认生成全生命周期 CI/CD 工作流 (`.github/workflows/agore-skill.yml`)**：
   - 当 `!opts.NoCI` 时，生成 `<workdir>/.github/workflows/agore-skill.yml`（若文件已存在且未传 `--force`，则保留原文件不报错）：
     ```yaml
     name: Skill Lifecycle

     on:
       pull_request:
       push:
         branches: [main]
         tags:
           - "*/v*"
           - "v*"

     permissions:
       contents: write

     jobs:
       verify:
         if: ${{ !startsWith(github.ref, 'refs/tags/') }}
         runs-on: ubuntu-latest
         steps:
           - uses: actions/checkout@v4
             with:
               fetch-depth: 0
           - uses: actions/setup-go@v5
             with:
               go-version: stable
           - name: Install agore-skill
             run: go install github.com/agore-dev/agore-skill/cmd/agore-skill@latest
           - name: Inspect changed skills
             run: agore-skill inspect --changed
           - name: Lint changed skills
             run: agore-skill lint --changed --strict
           - name: Evaluate skills
             run: agore-skill eval

       release:
         if: startsWith(github.ref, 'refs/tags/')
         runs-on: ubuntu-latest
         steps:
           - uses: actions/checkout@v4
             with:
               fetch-depth: 0
           - uses: actions/setup-go@v5
             with:
               go-version: stable
           - name: Install agore-skill
             run: go install github.com/agore-dev/agore-skill/cmd/agore-skill@latest
           - name: Release skill
             env:
               GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
             run: agore-skill release --clean --tag "${GITHUB_REF_NAME}"
     ```

---

### M8: `--changed` 本地工作区感知与多 Tag 发版修复

1. **`ChangedFiles(root, base string)` (`internal/workspace/discover.go`)**：
   - 保持对无效 `base` 分支或无 Commit 仓库返回错误的行为（保证现有测试通过）。
   - 在 `git -C <root> diff --name-only <base>...HEAD` 成功返回的基础上，**额外执行** `git -C <root> status --porcelain`：
     - 解析 porcelain 输出的每一行（提取工作区修改、暂存区修改及未跟踪文件路径；若为重命名 `old -> new` 则取 `new`），合并去重后返回。
     - 这样开发者在本地修改了 `SKILL.md` 尚未 `git commit` 时，运行 `agore-skill lint --changed` 或 `agore-skill inspect --changed` 也能立即捕获变更！
2. **多 Tag 与 CI 环境变量感知 (`internal/cli/root.go` & `internal/cli/release.go`)**：
   - 在 `runRelease` 中，当 `--tag` 未显式传入时：
     - 若 `--skill <name>` 已传入且 `app.DescribeTag` 未被测试 Mock 覆盖，可优先通过 `git -C <root> tag --points-at HEAD` 查找匹配 `<name>/v*` 的 Tag。
     - 若环境变量 `GITHUB_REF_TYPE == "tag"` 且 `GITHUB_REF_NAME != ""`，优先使用 `GITHUB_REF_NAME`。
   - 改进 `gitDescribeTag(root string)`：
     - 先执行 `git -C <root> tag --points-at HEAD`，按行过滤出符合 `<skill>/v*` 或 `v*` SemVer 规范的 Tag（按字典序稳定排序取第一个）；若为空再回退调用 `git -C <root> describe --tags --exact-match HEAD` 以输出详细错误。

---

## 3. 执行与验收清单 (Verification Checklist)

请按顺序完成以下步骤并逐项验证：

1. **Step 1**：实施 **M1 & M2**（`main.go`, `.goreleaser.yaml`, `internal/config`），补充 `config_test.go` 测试 `skill.exclude` 与旧 `skill.release.exclude` 的兼容合并。
2. **Step 2**：实施 **M3, M4, M5, M6**（`internal/skill`, `internal/inspect`, `internal/lint`, `internal/ui`），在对应 `*_test.go` 中新增单测覆盖：
   - 句尾带 `.` 的引用（如 `See references/guide.md.`）与 `./scripts/run.sh` 引用；
   - `SKILL.md` -> `references/a.md` -> `references/b.md` 的二级传递引用不报 `CTX-003` 孤儿；
   - 二进制文件（含 `\x00`）`Binary: true`、`Tokens == 0` 且不触发 `SEC-001`；
   - `.gitignore`、`.DS_Store`、`dist/`、`agore.yaml`、`evals/**` 被 `inspect.AnalyzeWithOptions` 自动排除；
   - Frontmatter 含未知字段（如 `allowed_tools: bash`）触发 `SPEC-001` Error；
   - `inspect` 报告与 UI 包含 `LatestVersion` 与 `UnreleasedCommits`。
3. **Step 3**：实施 **M7 & M8**（`internal/workspace`, `internal/cli`），在 `discover_test.go` 和 `cli_test.go` 中新增单测覆盖：
   - `init` 生成 `.gitignore` 和 `.github/workflows/agore-skill.yml`（以及 `--no-ci` 跳过）；
   - `ChangedFiles` 包含未提交的本地修改文件；
   - `agore-skill --version` 正常输出版本号。
4. **Step 4**：运行全量门禁验证：
   - `go test -race ./...`
   - `sh scripts/coverage.sh`（确保总覆盖率 >= 90.0%）
   - `sh scripts/e2e.sh`
   - **切记不要 `git commit` `HANDOFF.md`**。
