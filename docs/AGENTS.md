# Fumadocs

This site is built with [Fumadocs](https://fumadocs.dev) on Next.js. The APIs and conventions of Fumadocs may differ from your training data, so check its docs for the task at hand:

- Writing pages: https://fumadocs.dev/docs/next/markdown.md
- Organizing pages and folders: https://fumadocs.dev/docs/next/page-conventions.md
- Customizing the UI: https://fumadocs.dev/docs/next/guides/customize-ui.md
- Changing the theme and colors: https://fumadocs.dev/docs/ui/theme.md
- Upgrading Fumadocs: https://fumadocs.dev/docs/next/upgrade.md
- Other tasks: https://fumadocs.dev/llms.txt lists every docs page.

## Chinese terminology (zh content)

Use these consistently in `content/docs/zh/**` (Simplified Chinese, 中文标点):

- **Skill** — keep in English, never 技能 (e.g. “Skill 目录”, “Skill 发布”).
- Agent Skill → Agent Skill（不译）；frontmatter → 首次 “frontmatter（头部元数据）”，其后 frontmatter
- progressive disclosure → 渐进式披露；token budget → Token 预算；token → Token
- lint / lint rule → lint / lint 规则；severity → 严重级别；trigger → 触发条件
- release → 发布；snapshot → 快照；bundle (n./v.) → 打包 / 归档；publisher → 发布器
- tag → Tag；workspace → 工作区；quadrant → 象限；SSOT → 单一事实来源（SSOT）
- scaffold → 脚手架（生成）；entrypoint → 入口文件；budget → 预算；footprint → 上下文占用
- orphan → 孤儿文件；dead reference → 失效引用；kebab-case → kebab-case（不译）
- Tutorials → 教程；How-to guides → 操作指南；Reference → 参考；Explanation → 说明
- verbatim-untranslated: commands, flags, paths, file names, rule IDs
  (`SPEC-001`…), config keys, JSON/YAML fields, real CLI output, error messages.
