# Release · 不改一行正文，靠 Git Tag 实现可复现发布

> 本地快照零配置演练，独立 Git Tag 正式打包，一次构建生成确定性归档、校验和与多上游发布产物。

## 两条核心不变式

1. **零正文侵入**：版本只存在于独立 Git Tag（`<skill>/vX.Y.Z`）。`release` 绝不改写 `SKILL.md`，也不产生冗余版本 Commit。
2. **离线确定性**：同一份源码在任何机器产出字节级一致的归档与校验和（固定归档时间戳、确定性排序、共享文件过滤管道）。正式发布前强制通过 Lint 门禁。

## 两种模式

- **本地快照（`--snapshot`）**：零配置（无需 `agore.yaml`）、无需 Tag、不要求工作区干净、固定版本 `v0.0.0-snapshot`、从不上传远端。
- **正式发布**：HEAD 需存在精确版本 Tag（或 `--tag` 指定）、工作区必须干净、需配置 `agore.yaml`、按 `skill.release.publishers` 发布至 GitHub Releases / ClawHub。

## 四步发布流水线

1. 本地快照演练：`agore-skill release --skill demo-skill --snapshot --clean`
2. 打独立 Tag：`git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0`
3. Lint 门禁与确定性打包：`agore-skill release`
4. 按 `publishers` 顺序分发（快照模式永远不上传）。

四个产物写入 `dist/`：`<skill>_<version>.zip`、`.tar.gz`、`_checksums.txt`（SHA-256，兼容 `sha256sum -c`）与 `_CHANGELOG.md`（含消费端安装命令）。

## 安全中止护栏

CLI 会中止于：工作区不干净（`Working tree is not clean; commit or stash changes before releasing x`）、HEAD 缺少精确 Tag（`No exact tag on HEAD (use --tag or --snapshot)`）、Tag 格式非法（`Tag "wrongtag" is not <skill>/vX.Y.Z or vX.Y.Z.`）、Tag 前缀指向未知 Skill，以及 Lint 阻断项。

下一步：[快速开始](https://skill.agore.dev/zh/quickstart.md) · [发布产物格式参考](https://skill.agore.dev/zh/docs/reference/release-format.md)
