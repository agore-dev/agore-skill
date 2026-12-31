# Lint · 把 Skill 质量与上下文预算写进确定性门禁

> 静态检查、离线 Token 预算与 GitHub SARIF 集成。全流程离线确定性执行，不改动你的 SKILL.md 语义。

## L1 / L2 / L3 三层上下文模型

- **L1 元数据**（frontmatter `name` + `description`）：始终常驻上下文，默认预算 120 tokens。
- **L2 正文**（`SKILL.md` Markdown 主体）：触发时加载，默认预算 2500 tokens / 300 行。
- **L3 按需扩展**（`references/`、`scripts/`、`assets/`）：显式读取时才消耗，不挤占入口预算。

预算超标默认是 Warning（规则 `CTX-001`）而非硬阻断：上下文偏贵不代表逻辑损坏。在 `agore.yaml` 调整阈值，用 `--strict` 升级为 CI 门禁。

## 十条确定性规则

`agore-skill lint` 按固定顺序运行十条规则，按职责分组：

- `SPEC` — `SPEC-001`（入口文件 / frontmatter 有效性，Error）、`SPEC-002`（名称合法且与目录一致，Error）、`SPEC-003`（description / compatibility 长度，Error）
- `LAYOUT` — `LAYOUT-001`（目录嵌套过深，Error）
- `TRIG` — `TRIG-001`（触发措辞，Warning）
- `CTX` — `CTX-001`（预算超标，Warning）、`CTX-002`（失效引用，Error）、`CTX-003`（孤立文件，Warning）
- `SEC` — `SEC-001`（硬编码密钥或本机绝对路径，Error）、`SEC-002`（脚本权限 / shebang，Warning）

`--fix` 只应用确定安全的修复：`SPEC-001` 的 `allowed_tools` → `allowed-tools` 重命名、`SPEC-002` 名称规范化、`SEC-002` 为已有 shebang 的脚本补 `+x`。完整规则表见 <https://skill.agore.dev/zh/docs/reference/lint-rules.md>。

## 终端演示

```bash
agore-skill inspect          # L1/L2/L3 预算面板
agore-skill lint --strict    # 任何 Warning 都以退出码 1 失败
```

## 接入 CI 与 GitHub 代码扫描

```yaml
- uses: agore-dev/setup-agore@73c087a316e80061d7a7ab9124117105a34bf3ff # v0.1.0
  with:
    plugins: skill
- run: agore skill lint --strict --changed
```

`--format sarif` 输出 SARIF 2.1.0，配合 `github/codeql-action/upload-sarif` 标注到 PR 对应行（步骤需 `if: always()` 与 `security-events: write`）。可用 `skill.lint.ignore` 按需忽略非强制规则，`CTX-002` 与 `SEC-001` 不建议关闭。

下一步：[Release](https://skill.agore.dev/zh/release.md) · [CLI 命令参考](https://skill.agore.dev/zh/docs/reference/cli.md)
