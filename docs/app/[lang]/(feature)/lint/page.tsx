import Link from 'next/link';
import type { Metadata } from 'next';
import {
  ArrowRight,
  ArrowUpRight,
  Braces,
  FolderTree,
  Gauge,
  KeyRound,
  Radar,
  ShieldAlert,
  ShieldCheck,
} from 'lucide-react';
import { VhsDemo } from '@/components/vhs-demo';
import { Terminal, TerminalLine } from '@/components/terminal';
import { CodePanel } from '@/components/agore/code-panel';
import { SiteFooter } from '@/components/agore/site-footer';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: React.ReactNode;
  heroText: string;
  modelEyebrow: string;
  modelHeading: React.ReactNode;
  layers: {
    id: string;
    title: string;
    scope: string;
    budget: string;
    barLabel: string;
    barPct: number;
    text: string;
  }[];
  modelNoteTitle: string;
  modelNote: string;
  rulesEyebrow: string;
  rulesHeading: React.ReactNode;
  rulesText: string;
  rulesLink: string;
  groups: { name: string; icon: 'spec' | 'layout' | 'trig' | 'ctx' | 'sec'; rules: Rule[] }[];
  fixNoteTitle: string;
  fixNote: string;
  demoEyebrow: string;
  demoHeading: React.ReactNode;
  demoText: string;
  demoCaptions: [string, string];
  ciEyebrow: string;
  ciHeading: React.ReactNode;
  ciText: string;
  ciSteps: { title: string; text: string }[];
  ignoreCaption: string;
  nextEyebrow: string;
  nextTitle: string;
  nextSteps: { title: string; text: string; href: string; external?: boolean }[];
};

type Rule = {
  id: string;
  level: 'Error' | 'Warning';
  summary: string;
  fix: string;
};

const zh: Copy = {
  badge: 'Lint · 确定性质量门禁',
  heroTitle: (
    <>
      把 Skill 质量与上下文预算，
      <br />
      写进<span className="text-brand-mint-ink dark:text-brand-mint">确定性门禁</span>。
    </>
  ),
  heroText:
    '静态检查、离线 Token 预算与 GitHub SARIF 集成。全流程离线确定性执行，不改动你的 SKILL.md 语义。',
  modelEyebrow: '01 · 三层上下文模型',
  modelHeading: 'L1 / L2 / L3，逐层管住上下文预算',
  layers: [
    {
      id: 'L1',
      title: '元数据',
      scope: 'frontmatter name + description',
      budget: '120 tokens · 始终常驻',
      barLabel: '21 / 120 tokens',
      barPct: 18,
      text: 'Agent 枚举可用 Skill 时，name 与 description 始终占用上下文，因此预算最严格。',
    },
    {
      id: 'L2',
      title: '正文',
      scope: 'SKILL.md Markdown 主体',
      budget: '2500 tokens / 300 行 · 触发时加载',
      barLabel: '128 / 2500 tokens',
      barPct: 5,
      text: 'Skill 被触发时才加载正文，超限时提示拆分细节到 references/ 按需加载。',
    },
    {
      id: 'L3',
      title: '按需扩展',
      scope: 'references/ · scripts/ · assets/',
      budget: '显式读取时消耗 · 不占入口预算',
      barLabel: '108 tokens（guide.md）',
      barPct: 34,
      text: '详细文档、脚本与素材只在 Agent 显式读取时消耗上下文，不挤占入口预算。',
    },
  ],
  modelNoteTitle: '为什么默认是 Warning 而不是硬阻断',
  modelNote:
    '超预算意味着上下文偏贵，并不代表 Skill 逻辑损坏。团队可以在 agore.yaml 里调整阈值，并用 --strict 把它升级为 CI 门禁。',
  rulesEyebrow: '02 · 十条确定性规则',
  rulesHeading: '十条规则，五组职责，Error 与 Warning 分明',
  rulesText:
    'agore-skill lint 按固定顺序对每个 Skill 运行十条规则，全程离线、结果恒定。规则按职责分为五组。',
  rulesLink: '查看完整规则表',
  groups: [
    {
      name: 'SPEC',
      icon: 'spec',
      rules: [
        { id: 'SPEC-001', level: 'Error', summary: '入口文件缺失、frontmatter 无效，或存在未知顶层字段', fix: '仅 allowed_tools → allowed-tools' },
        { id: 'SPEC-002', level: 'Error', summary: 'name 格式非法或与目录名不一致', fix: '仅规范化并小写化后等于 NFKC 目录名时' },
        { id: 'SPEC-003', level: 'Error', summary: 'description 为空 / 超长，或 compatibility 超长', fix: '—' },
      ],
    },
    {
      name: 'LAYOUT',
      icon: 'layout',
      rules: [
        { id: 'LAYOUT-001', level: 'Error', summary: '目录嵌套超过两层，消费端无法自动发现', fix: '—' },
      ],
    },
    {
      name: 'TRIG',
      icon: 'trig',
      rules: [
        { id: 'TRIG-001', level: 'Warning', summary: '描述不足 40 码点或缺少按词边界匹配的触发措辞', fix: '—' },
      ],
    },
    {
      name: 'CTX',
      icon: 'ctx',
      rules: [
        { id: 'CTX-001', level: 'Warning', summary: 'L1 / L2 Token 或正文行数超出预算', fix: '—' },
        { id: 'CTX-002', level: 'Error', summary: '直接或链式引用的 references/*.md 文件不存在', fix: '—' },
        { id: 'CTX-003', level: 'Warning', summary: 'references/ 或 scripts/ 中存在不可达的孤立文件', fix: '—' },
      ],
    },
    {
      name: 'SEC',
      icon: 'sec',
      rules: [
        { id: 'SEC-001', level: 'Error', summary: '文本文件中出现硬编码密钥或本机绝对路径', fix: '—' },
        { id: 'SEC-002', level: 'Warning', summary: 'scripts/ 下脚本缺少 +x 权限或 #! shebang', fix: '仅对已有 shebang 的脚本补 +x' },
      ],
    },
  ],
  fixNoteTitle: '--fix 的边界',
  fixNote:
    '只有确定安全且不改变作者意图的修改才会自动应用：SPEC-001 的键名重命名、SPEC-002 的名称规范化、SEC-002 的补充执行位。其余问题必须人工处理。',
  demoEyebrow: '03 · 真实终端演示',
  demoHeading: '真实录屏，不造假',
  demoText:
    '所有录屏均由 VHS 基于真实 CLI 运行录制。inspect 输出 L1/L2/L3 预算面板，lint --strict 让任何 Warning 都以退出码 1 失败。',
  demoCaptions: [
    'inspect 的 L1/L2/L3 预算面板：进度条与渐进式披露树。',
    'lint --strict 运行效果：十条规则全部通过，退出码为 0。',
  ],
  ciEyebrow: '04 · 接入 CI 与 GitHub 代码扫描',
  ciHeading: '一条命令进 PR 门禁，SARIF 标注到行',
  ciText:
    '在 PR 流水线里用 --changed 只检查本次改动的 Skill，配合可复用的 GitHub Action 与 SARIF 上传，把告警精确标注到 PR diff。',
  ciSteps: [
    { title: '检出完整历史', text: '--changed 需要 workspace.base 分支可计算差异，检出时带 fetch-depth: 0。' },
    { title: '运行可复用 Action', text: 'agore-dev/agore-skill Action 自带 SHA-256 校验的发布包，args 直接传 lint --strict --changed。' },
    { title: '上传 SARIF', text: '加 --sarif 输出 SARIF 2.1.0，配合 github/codeql-action/upload-sarif 标注到对应行；步骤需要 if: always()。' },
    { title: '按需忽略规则', text: '非强制规则可在 agore.yaml 的 skill.lint.ignore 中跳过；CTX-002 与 SEC-001 不建议关闭。' },
  ],
  ignoreCaption: 'skill.lint.ignore 按需忽略示例',
  nextEyebrow: '下一步',
  nextTitle: '质量门禁之后',
  nextSteps: [
    { title: 'Release', text: '不改一行正文，靠 Git Tag 实现可复现发布。', href: '/release' },
    { title: 'CLI 参考', text: 'inspect 与 lint 的完整参数、默认值与退出码。', href: '/docs/reference/cli' },
  ],
};

const en: Copy = {
  badge: 'Lint · Deterministic quality gates',
  heroTitle: (
    <>
      Turn Skill quality and context budgets{' '}
      <br className="hidden md:block" />
      into <span className="text-brand-mint-ink dark:text-brand-mint">deterministic gates</span>.
    </>
  ),
  heroText:
    'Static checks, offline token budgets and GitHub SARIF integration. Fully offline and deterministic — never rewriting the semantics of your SKILL.md.',
  modelEyebrow: '01 · Three-layer context model',
  modelHeading: 'L1 / L2 / L3 — context budgeted layer by layer',
  layers: [
    {
      id: 'L1',
      title: 'Metadata',
      scope: 'frontmatter name + description',
      budget: '120 tokens · always resident',
      barLabel: '21 / 120 tokens',
      barPct: 18,
      text: 'name and description stay in context whenever an agent lists available skills, so the budget is tightest here.',
    },
    {
      id: 'L2',
      title: 'Body',
      scope: 'SKILL.md Markdown body',
      budget: '2500 tokens / 300 lines · loaded on trigger',
      barLabel: '128 / 2500 tokens',
      barPct: 5,
      text: 'The body loads only when the skill triggers; overruns hint to move details into references/ for on-demand loading.',
    },
    {
      id: 'L3',
      title: 'On-demand extras',
      scope: 'references/ · scripts/ · assets/',
      budget: 'consumed on explicit read · never in entry budget',
      barLabel: '108 tokens (guide.md)',
      barPct: 34,
      text: 'Long-form docs, scripts and assets cost context only when an agent reads them explicitly, never squeezing the entry budget.',
    },
  ],
  modelNoteTitle: 'Why budgets are warnings, not hard errors',
  modelNote:
    'An overrun means context is getting expensive, not that the skill is broken. Tune thresholds in agore.yaml and promote them to a CI gate with --strict.',
  rulesEyebrow: '02 · Ten deterministic rules',
  rulesHeading: 'Ten rules, five groups, Error vs Warning at a glance',
  rulesText:
    'agore-skill lint runs ten rules in a fixed order against every skill, fully offline with stable results. Rules are grouped by responsibility.',
  rulesLink: 'See the full rule table',
  groups: [
    {
      name: 'SPEC',
      icon: 'spec',
      rules: [
        { id: 'SPEC-001', level: 'Error', summary: 'Missing entry file, invalid frontmatter, or unknown top-level fields', fix: 'allowed_tools → allowed-tools only' },
        { id: 'SPEC-002', level: 'Error', summary: 'Illegal name format or mismatch with the directory name', fix: 'only when normalized + lowercased equals the NFKC dir name' },
        { id: 'SPEC-003', level: 'Error', summary: 'Empty / oversized description, or oversized compatibility', fix: '—' },
      ],
    },
    {
      name: 'LAYOUT',
      icon: 'layout',
      rules: [
        { id: 'LAYOUT-001', level: 'Error', summary: 'Directory nested more than two levels, invisible to consumers', fix: '—' },
      ],
    },
    {
      name: 'TRIG',
      icon: 'trig',
      rules: [
        { id: 'TRIG-001', level: 'Warning', summary: 'Description under 40 code points or missing a word-boundary trigger phrase', fix: '—' },
      ],
    },
    {
      name: 'CTX',
      icon: 'ctx',
      rules: [
        { id: 'CTX-001', level: 'Warning', summary: 'L1 / L2 tokens or body line count over budget', fix: '—' },
        { id: 'CTX-002', level: 'Error', summary: 'A referenced file (directly or via references/*.md chains) does not exist', fix: '—' },
        { id: 'CTX-003', level: 'Warning', summary: 'Unreachable orphan files under references/ or scripts/', fix: '—' },
      ],
    },
    {
      name: 'SEC',
      icon: 'sec',
      rules: [
        { id: 'SEC-001', level: 'Error', summary: 'Hardcoded secrets or local absolute paths in text files', fix: '—' },
        { id: 'SEC-002', level: 'Warning', summary: 'Scripts under scripts/ missing the +x bit or a #! shebang', fix: '+x only for scripts that already have a shebang' },
      ],
    },
  ],
  fixNoteTitle: 'The --fix boundary',
  fixNote:
    'Only provably safe repairs apply automatically: the SPEC-001 key rename, SPEC-002 name normalization, and SEC-002 executable-bit restoration. Everything else needs a human.',
  demoEyebrow: '03 · Real terminal demos',
  demoHeading: 'Real recordings, never mocked',
  demoText:
    'Every recording is rendered by VHS from a real CLI run. inspect prints the L1/L2/L3 budget panel; lint --strict fails with exit code 1 on any warning.',
  demoCaptions: [
    'The inspect L1/L2/L3 budget panel: progress bars and the progressive-disclosure tree.',
    'lint --strict in action: all ten rules pass with exit code 0.',
  ],
  ciEyebrow: '04 · CI gates & GitHub code scanning',
  ciHeading: 'One command in the PR gate, SARIF annotated to the line',
  ciText:
    'In a PR pipeline, --changed checks only the skills you touched. Pair the reusable GitHub Action with a SARIF upload to annotate alerts onto the PR diff.',
  ciSteps: [
    { title: 'Check out full history', text: '--changed needs the workspace.base branch to compute diffs, so check out with fetch-depth: 0.' },
    { title: 'Run the reusable Action', text: 'The agore-dev/agore-skill Action downloads a SHA-256-verified release package; pass args: lint --strict --changed.' },
    { title: 'Upload SARIF', text: 'Add --sarif to emit SARIF 2.1.0 and upload it with github/codeql-action/upload-sarif; the step needs if: always().' },
    { title: 'Ignore rules on demand', text: 'Non-mandatory rules can be skipped via skill.lint.ignore in agore.yaml; keep CTX-002 and SEC-001 on.' },
  ],
  ignoreCaption: 'Ignore selected rules via skill.lint.ignore',
  nextEyebrow: 'Next steps',
  nextTitle: 'After the quality gate',
  nextSteps: [
    { title: 'Release', text: 'Ship reproducible releases from Git tags without touching SKILL.md.', href: '/release' },
    { title: 'CLI reference', text: 'Full flags, defaults and exit codes for inspect and lint.', href: '/docs/reference/cli' },
  ],
};

const groupIcons = {
  spec: Braces,
  layout: FolderTree,
  trig: Radar,
  ctx: Gauge,
  sec: KeyRound,
};

function Eyebrow({ children }: { children: React.ReactNode }) {
  return (
    <div className="eyebrow mb-4">
      <span className="h-px w-8 bg-brand-mint" aria-hidden="true" />
      {children}
    </div>
  );
}

const levelBadge: Record<'Error' | 'Warning', string> = {
  Error:
    'border-[#C43D4B]/30 bg-[#C43D4B]/10 text-[#A03040] dark:border-[#E45B69]/40 dark:bg-[#E45B69]/10 dark:text-[#F08C98]',
  Warning:
    'border-amber-600/30 bg-amber-500/10 text-amber-700 dark:border-amber-400/40 dark:bg-amber-400/10 dark:text-amber-300',
};

export function generateStaticParams() {
  return [{ lang: 'en' }, { lang: 'zh' }];
}

export async function generateMetadata(props: { params: Promise<{ lang: string }> }): Promise<Metadata> {
  const { lang } = await props.params;
  const zhLang = lang === 'zh';
  return {
    title: zhLang ? 'Lint · 确定性质量门禁' : 'Lint — deterministic quality gates',
    description: zhLang
      ? '静态检查、离线 Token 预算与 GitHub SARIF 集成，全流程离线确定性执行。'
      : 'Static checks, offline token budgets and GitHub SARIF integration, fully offline and deterministic.',
    alternates: {
      canonical: `/${lang}/lint`,
      languages: { en: '/en/lint', zh: '/zh/lint', 'x-default': '/en/lint' },
    },
  };
}

export default async function LintPage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;

  const sarifWorkflow = `permissions:
  security-events: write

steps:
  - name: Lint skills
    run: agore-skill lint --strict --sarif > results.sarif
  - name: Upload SARIF
    if: always()
    uses: github/codeql-action/upload-sarif@v4
    with:
      sarif_file: results.sarif`;

  const ignoreYaml = `# agore.yaml
skill:
  lint:
    ignore:
      - TRIG-001
      - CTX-003`;

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero */}
      <section>
        <div className="relative overflow-hidden border-b border-border">
          <div className="surface-grid pointer-events-none absolute inset-0 opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_92%)]" aria-hidden="true" />
          <div className="relative z-10 mx-auto flex max-w-4xl flex-col items-center gap-6 px-6 pt-16 pb-12 text-center md:pt-24">
            <div className="inline-flex max-w-full items-center gap-2 border border-border bg-card py-1 pr-3 pl-1 text-[14px] text-muted-foreground shadow-[0_1px_2px_rgba(17,19,24,0.03)]">
              <span className="bg-brand-mint-soft px-2 py-0.5 text-[13px] font-semibold tracking-wide text-brand-mint-ink uppercase dark:bg-brand-mint dark:text-[#07241A]">
                {t.badge}
              </span>
            </div>
            <h1 className="display display-hero max-w-4xl">{t.heroTitle}</h1>
            <p className="lede text-balance">{t.heroText}</p>
          </div>
        </div>
      </section>

      {/* 01 · L1/L2/L3 context model */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.modelEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.modelHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.layers.map((layer) => (
              <div
                key={layer.id}
                className="brand-panel flex flex-col gap-4 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <div className="flex items-baseline justify-between gap-2">
                  <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">
                    <span className="text-brand-mint-ink dark:text-brand-mint">{layer.id}</span>
                    <span className="mx-2 text-muted-foreground">·</span>
                    {layer.title}
                  </h3>
                </div>
                <p className="font-mono text-[13px] leading-relaxed text-muted-foreground">{layer.scope}</p>
                <div>
                  <div className="flex items-center justify-between gap-2 font-mono text-[13px] text-muted-foreground">
                    <span>{layer.barLabel}</span>
                  </div>
                  <div
                    className="mt-2 h-2 w-full overflow-hidden bg-muted"
                    role="img"
                    aria-label={`${layer.id} ${layer.barLabel}`}
                  >
                    <div className="h-full bg-brand-mint" style={{ width: `${layer.barPct}%` }} />
                  </div>
                  <p className="mt-2 font-mono text-[13px] font-medium text-brand-mint-ink dark:text-brand-mint">
                    {layer.budget}
                  </p>
                </div>
                <p className="text-[15px] leading-7 text-muted-foreground">{layer.text}</p>
              </div>
            ))}
          </div>
          <div className="brand-panel mt-4 flex flex-col gap-2 border-l-2 border-l-brand-mint p-6">
            <p className="flex items-center gap-2 text-[15px] font-semibold">
              <ShieldCheck className="size-4 text-brand-mint-ink dark:text-brand-mint" aria-hidden="true" />
              {t.modelNoteTitle}
            </p>
            <p className="text-[15px] leading-7 text-muted-foreground">{t.modelNote}</p>
          </div>
        </div>
      </section>

      {/* 02 · Ten rules */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-4 flex flex-col gap-3">
            <Eyebrow>{t.rulesEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.rulesHeading}</h2>
            <p className="lede">{t.rulesText}</p>
          </div>
          <div className="mb-8 flex justify-end">
            <Link
              href={`/${lang}/docs/reference/lint-rules`}
              className="inline-flex items-center gap-1 text-[15px] font-medium text-brand-mint-ink underline-offset-4 hover:underline dark:text-brand-mint"
            >
              {t.rulesLink}
              <ArrowUpRight className="size-4" aria-hidden="true" />
            </Link>
          </div>
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {t.groups.map((group) => {
              const Icon = groupIcons[group.icon];
              return (
                <div key={group.name} className="brand-panel flex flex-col p-6">
                  <div className="mb-4 flex items-center gap-2 border-b border-border pb-3">
                    <span className="flex size-8 items-center justify-center border border-[#0A6B4A]/20 bg-brand-mint-soft text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                      <Icon className="size-4" aria-hidden="true" />
                    </span>
                    <h3 className="font-mono text-[15px] font-semibold tracking-wide">{group.name}</h3>
                  </div>
                  <ul className="flex flex-col gap-3">
                    {group.rules.map((rule) => (
                      <li key={rule.id} className="flex flex-col gap-1.5">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-mono text-[13px] font-semibold">{rule.id}</span>
                          <span
                            className={cn(
                              'border px-1.5 py-0.5 font-mono text-[13px] leading-none font-medium',
                              levelBadge[rule.level],
                            )}
                          >
                            {rule.level}
                          </span>
                        </div>
                        <p className="text-[15px] leading-relaxed text-muted-foreground">{rule.summary}</p>
                        <p className="font-mono text-[13px] text-muted-foreground">
                          --fix: {rule.fix}
                        </p>
                      </li>
                    ))}
                  </ul>
                </div>
              );
            })}
            <div className="brand-panel flex flex-col justify-center gap-2 border-l-2 border-l-brand-mint p-6 md:col-span-2 xl:col-span-1">
              <p className="flex items-center gap-2 text-[15px] font-semibold">
                <ShieldAlert className="size-4 text-brand-mint-ink dark:text-brand-mint" aria-hidden="true" />
                {t.fixNoteTitle}
              </p>
              <p className="text-[15px] leading-7 text-muted-foreground">{t.fixNote}</p>
            </div>
          </div>
        </div>
      </section>

      {/* 03 · Real terminal & VHS demos */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.demoEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.demoHeading}</h2>
            <p className="lede">{t.demoText}</p>
          </div>
          <div className="grid gap-8 lg:grid-cols-2">
            <figure className="not-prose my-0">
              <Terminal
                dark
                title="agore-skill inspect"
                className="my-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              >
                <TerminalLine type="output" noWrap>╭─────────────────────────────────────────────╮</TerminalLine>
                <TerminalLine type="output" noWrap>│ demo-skill  skills/demo-skill  [unreleased] │</TerminalLine>
                <TerminalLine type="output" noWrap>│ L1 Metadata: 21 / 120 tokens                │</TerminalLine>
                <TerminalLine type="output" noWrap>│   ████░░░░░░░░░░░░░░░░░░░░                  │</TerminalLine>
                <TerminalLine type="output" noWrap>│ L2 Body: 128 / 2500 tokens (20 / 300 lines) │</TerminalLine>
                <TerminalLine type="output" noWrap>│   █░░░░░░░░░░░░░░░░░░░░░░░                  │</TerminalLine>
                <TerminalLine type="output" noWrap>│                                             │</TerminalLine>
                <TerminalLine type="output" noWrap>│ L3 Progressive Disclosure  108 tokens       │</TerminalLine>
                <TerminalLine type="output" noWrap>│ SKILL.md                                    │</TerminalLine>
                <TerminalLine type="output" noWrap>│ ╰──references/                              │</TerminalLine>
                <TerminalLine type="output" noWrap>│    ╰──guide.md (108 tokens)                 │</TerminalLine>
                <TerminalLine type="output" noWrap>╰─────────────────────────────────────────────╯</TerminalLine>
              </Terminal>
              <figcaption className="mt-2 text-sm text-muted-foreground">{t.demoCaptions[0]}</figcaption>
            </figure>
            <figure className="not-prose my-0">
              <Terminal
                dark
                title="agore-skill lint --strict"
                className="my-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              >
                <TerminalLine type="command">agore-skill lint --strict</TerminalLine>
                <TerminalLine type="output" tone="success">✓ No lint issues found.</TerminalLine>
              </Terminal>
              <VhsDemo
                name="workflow-lint"
                caption={t.demoCaptions[1]}
                alt={t.demoCaptions[1]}
                className="mb-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              />
            </figure>
          </div>
        </div>
      </section>

      {/* 04 · CI & SARIF */}
      <section className="border-t border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.ciEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.ciHeading}</h2>
            <p className="lede">{t.ciText}</p>
          </div>
          <div className="grid gap-4 md:grid-cols-2">
            <div className="brand-panel flex flex-col gap-4 p-6">
              <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">
                GitHub Actions
              </h3>
              <CodePanel
                title=".github/workflows/agore-skill.yml"
                code={`- uses: agore-dev/agore-skill@v0.4.0
  with:
    args: lint --strict --changed`}
              >
                <pre className="font-mono text-[0.8125rem] leading-relaxed text-[#C9CFD9]">
                  <code>
                    <span className="text-[#9BA3B0]">- uses: </span>
                    agore-dev/agore-skill@v0.4.0
                    {'\n'}
                    <span className="text-[#9BA3B0]">  with:</span>
                    {'\n'}
                    <span className="text-[#9BA3B0]">    args: </span>
                    lint --strict --changed
                  </code>
                </pre>
              </CodePanel>
              <CodePanel title="SARIF upload" code={sarifWorkflow}>
                <pre className="font-mono text-[0.8125rem] leading-relaxed whitespace-pre text-[#C9CFD9]">
                  {sarifWorkflow}
                </pre>
              </CodePanel>
            </div>
            <div className="flex flex-col gap-4">
              <ol className="flex flex-col gap-3">
                {t.ciSteps.map((step, index) => (
                  <li key={step.title} className="brand-panel flex gap-4 p-5">
                    <span className="flex size-8 shrink-0 items-center justify-center border border-[#0A6B4A]/20 bg-brand-mint-soft font-mono text-[13px] font-semibold text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                      {String(index + 1).padStart(2, '0')}
                    </span>
                    <div>
                      <h3 className="text-[15px] font-semibold">{step.title}</h3>
                      <p className="mt-1 text-[15px] leading-relaxed text-muted-foreground">{step.text}</p>
                    </div>
                  </li>
                ))}
              </ol>
              <CodePanel title={t.ignoreCaption} code={ignoreYaml}>
                <pre className="font-mono text-[0.8125rem] leading-relaxed whitespace-pre text-[#C9CFD9]">
                  {ignoreYaml}
                </pre>
              </CodePanel>
            </div>
          </div>
        </div>
      </section>

      {/* Next steps */}
      <section className="border-t border-border bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <Eyebrow>{t.nextEyebrow}</Eyebrow>
          <h2 className="h2-display mb-10">{t.nextTitle}</h2>
          <div className="grid gap-4 md:grid-cols-2">
            {t.nextSteps.map((step) => (
              <Link
                key={step.href}
                href={`/${lang}${step.href}`}
                className="brand-panel group flex flex-col gap-2 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="inline-flex items-center gap-1 text-[15px] font-semibold text-brand-mint-ink dark:text-brand-mint">
                  {step.title}
                  <ArrowRight className="size-4 transition-transform duration-200 motion-safe:group-hover:translate-x-0.5 motion-reduce:transition-none" aria-hidden="true" />
                </span>
                <span className="text-[15px] leading-relaxed text-muted-foreground">{step.text}</span>
              </Link>
            ))}
          </div>
        </div>
      </section>

      <SiteFooter lang={lang} />
    </main>
  );
}
