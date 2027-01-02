import Link from 'next/link';
import type { Metadata } from 'next';
import { ArrowRight, ArrowUpRight } from 'lucide-react';
import { TerminalLine } from '@/components/terminal';
import { DarkWindow } from '@/components/agore/dark-window';
import { HighlightedCode } from '@/components/agore/highlighted-code';
import { SiteFooter } from '@/components/agore/site-footer';
import { HeroBadge } from '@/components/agore/hero-badge';

type Copy = {
  badge: string;
  heroTitle: React.ReactNode;
  heroText: React.ReactNode;
  primaryCta: string;
  secondaryCta: string;
  budgetEyebrow: string;
  budgetHeading: string;
  budgetLede: string;
  boardLeft: string;
  boardRight: string;
  boardRows: {
    tag: string;
    target: string;
    barLabel?: string;
    barPct?: number;
    capsule?: string;
    note: string;
  }[];
  boardFooter: string;
  checksEyebrow: string;
  checksHeading: string;
  checksLede: string;
  checksLink: string;
  problems: { badge: string; title: string; text: string }[];
  ciEyebrow: string;
  ciHeading: string;
  ciLede: string;
  ciSteps: { title: string; text: string }[];
  nextCards: { eyebrow: string; title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'LINT',
  heroTitle: (
    <>
      控住上下文，
      <span className="inline-block">提前拦住问题。</span>
    </>
  ),
  heroText: (
    <>
      遵循{' '}
      <a
        href="https://agentskills.io"
        target="_blank"
        rel="noreferrer"
        className="text-brand-mint-ink underline decoration-brand-mint/70 underline-offset-4 hover:decoration-brand-mint dark:text-brand-mint"
      >
        Agent Skills
      </a>{' '}
      规范，离线可视化三层 Token 预算，一条命令跑完 10 项静态检查。
    </>
  ),
  primaryCta: '10 条规则参考',
  secondaryCta: '接入 CI',
  budgetEyebrow: '上下文预算',
  budgetHeading: '三层加载，预算一眼可见',
  budgetLede: '入口保持轻盈，长篇示例放进下一层，避免无谓消耗上下文。',
  boardLeft: 'agore-skill inspect · demo-skill',
  boardRight: '默认预算阈值',
  boardRows: [
    {
      tag: 'L1 · 始终加载',
      target: 'SKILL.md frontmatter',
      barLabel: '21 / 120 tokens',
      barPct: 18,
      note: '名称与触发简介，常驻列表上下文',
    },
    {
      tag: 'L2 · 触发加载',
      target: 'SKILL.md 正文',
      barLabel: '128 / 2500 tokens',
      barPct: 5,
      note: '命中后读入，只留核心流程（≤300 行）',
    },
    {
      tag: 'L3 · 按需读取',
      target: 'references/ · scripts/',
      capsule: '0 入口占用',
      note: '长篇手册、示例与脚本，翻到才读取',
    },
  ],
  boardFooter: '超预算默认仅提醒；加 --strict 升级为阻塞错误。',
  checksEyebrow: '静态检查',
  checksHeading: '10 条规则，离线即查即修',
  checksLede: '本地与 CI 结果一致，常见格式问题加 --fix 自动修复。',
  checksLink: '10 条规则详情',
  problems: [
    { badge: 'SPEC-001–003', title: '元数据与格式', text: '校验 Agent Skills 规范所需的 SKILL.md、字段拼写与目录名一致。' },
    { badge: 'LAYOUT-001', title: '目录层级', text: '拦截过深嵌套，确保下游工具可发现。' },
    { badge: 'TRIG-001', title: '触发描述', text: '检查触发条件是否清晰，避免从未命中。' },
    { badge: 'CTX-001–003', title: '体积与引用', text: '发现超预算长文、断链与孤立文件。' },
    { badge: 'SEC-001–002', title: '密钥与脚本', text: '拦截密钥、本机路径与脚本权限异常。' },
  ],
  ciEyebrow: 'CI 门禁',
  ciHeading: '合入主干前自动卡点',
  ciLede: '接入官方 Action，违规行直接标红在 PR Diff 中。',
  ciSteps: [
    { title: '引用官方 Action', text: '在 PR 触发时自动下载二进制并运行。' },
    { title: '上传 SARIF 报告', text: '违规行直接批注在 GitHub Code Scanning。' },
    { title: '按需配置忽略项', text: '在 agore.yaml 中声明项目级豁免规则。' },
  ],
  nextCards: [
    { eyebrow: '下一步', title: 'Release', text: '打一个 Tag，自动打包上架多平台。', href: '/release' },
    { eyebrow: '深入参考', title: '10 条 Lint 规则', text: '完整报错条件与 --fix 行为说明。', href: '/docs/reference/lint-rules' },
  ],
};

const en: Copy = {
  badge: 'LINT',
  heroTitle: 'Keep context lean. Catch defects early.',
  heroText: (
    <>
      Aligned with the{' '}
      <a
        href="https://agentskills.io"
        target="_blank"
        rel="noreferrer"
        className="text-brand-mint-ink underline decoration-brand-mint/70 underline-offset-4 hover:decoration-brand-mint dark:text-brand-mint"
      >
        Agent Skills
      </a>{' '}
      spec—inspect three-tier token budgets and run 10 deterministic checks offline.
    </>
  ),
  primaryCta: '10-rule Reference',
  secondaryCta: 'CI Setup',
  budgetEyebrow: 'CONTEXT BUDGET',
  budgetHeading: 'Three tiers, visible token budget',
  budgetLede: 'Keep entry metadata lean and load deep references only on demand.',
  boardLeft: 'agore-skill inspect · demo-skill',
  boardRight: 'Default thresholds',
  boardRows: [
    {
      tag: 'L1 · Always loaded',
      target: 'SKILL.md frontmatter',
      barLabel: '21 / 120 tokens',
      barPct: 18,
      note: 'Name & trigger summary, always in context',
    },
    {
      tag: 'L2 · On trigger',
      target: 'SKILL.md body',
      barLabel: '128 / 2,500 tokens',
      barPct: 5,
      note: 'Loaded on match; core workflow only (≤300 lines)',
    },
    {
      tag: 'L3 · On demand',
      target: 'references/ · scripts/',
      capsule: '0 entry cost',
      note: 'Deep guides and scripts, read only when opened',
    },
  ],
  boardFooter: 'Budget overruns warn by default; add --strict to fail the check.',
  checksEyebrow: 'STATIC LINT',
  checksHeading: '10 rules, deterministic and auto-fixable',
  checksLede: 'Identical results locally and in CI; pass --fix for safe auto-fixes.',
  checksLink: 'Rule reference',
  problems: [
    { badge: 'SPEC-001–003', title: 'Metadata & format', text: 'Verify Agent Skills SKILL.md structure, frontmatter keys, and folder name.' },
    { badge: 'LAYOUT-001', title: 'Directory depth', text: 'Flag deep nesting so downstream tools find files.' },
    { badge: 'TRIG-001', title: 'Trigger clarity', text: 'Ensure clear trigger cues so agents invoke it.' },
    { badge: 'CTX-001–003', title: 'Budget & links', text: 'Catch over-budget docs, broken links, and orphans.' },
    { badge: 'SEC-001–002', title: 'Secrets & scripts', text: 'Block leaked secrets, local paths, and bad modes.' },
  ],
  ciEyebrow: 'CI GATE',
  ciHeading: 'Gate pull requests automatically',
  ciLede: 'Run the official Action and annotate violations inline on PR diffs.',
  ciSteps: [
    { title: 'Use official Action', text: 'Download the binary and run on every PR.' },
    { title: 'Upload SARIF report', text: 'Annotate failing lines in GitHub Code Scanning.' },
    { title: 'Configure ignores', text: 'Declare scoped rule ignores in agore.yaml.' },
  ],
  nextCards: [
    { eyebrow: 'NEXT', title: 'Release', text: 'Tag once to package, verify, and publish.', href: '/release' },
    { eyebrow: 'REFERENCE', title: 'All 10 Lint Rules', text: 'Complete rule conditions and --fix behavior.', href: '/docs/reference/lint-rules' },
  ],
};

function Eyebrow({ children }: { children: React.ReactNode }) {
  return (
    <div className="eyebrow mb-4">
      <span className="h-px w-8 bg-brand-mint" aria-hidden="true" />
      {children}
    </div>
  );
}

const brandButton =
  'inline-flex h-11 items-center gap-2 border border-[#0A6B4A]/20 bg-brand-mint px-6 text-[15px] font-semibold text-[#07241A] shadow-[0_1px_2px_rgba(17,19,24,0.08)] transition-colors hover:bg-[#57d6a8] motion-safe:active:translate-y-px';
const outlineButton =
  'inline-flex h-11 items-center gap-2 border border-foreground/25 bg-card px-6 text-[15px] font-medium text-foreground transition-colors hover:border-foreground/45 hover:bg-muted/60 motion-safe:active:translate-y-px';

export function generateStaticParams() {
  return [{ lang: 'en' }, { lang: 'zh' }];
}

export async function generateMetadata(props: { params: Promise<{ lang: string }> }): Promise<Metadata> {
  const { lang } = await props.params;
  const zhLang = lang === 'zh';
  return {
    title: zhLang ? 'Lint · 控住上下文，提前拦住问题' : 'Lint — keep context lean, catch defects early',
    description: zhLang
      ? '离线可视化三层 Token 预算，一条命令跑完 10 项静态检查。'
      : 'Inspect three-tier token budgets and run 10 deterministic checks offline.',
    alternates: {
      canonical: `/${lang}/lint`,
      languages: { en: '/en/lint', zh: '/zh/lint', 'x-default': '/en/lint' },
    },
  };
}

const ciWorkflowYaml = `name: Validate Skills

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: agore-dev/setup-agore@73c087a316e80061d7a7ab9124117105a34bf3ff # v0.1.0
        with:
          plugins: skill
      - run: agore skill lint --strict --changed`;

const sarifYaml = `# .github/workflows/agore-skill.yml
permissions:
  security-events: write

steps:
  - name: Lint skills
    run: agore skill lint --strict --format sarif > results.sarif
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

export default async function LintPage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;
  const zhLang = lang === 'zh';

  const inspectPanel = (
    <div className="overflow-x-auto px-3 py-2">
      <TerminalLine dark type="output" noWrap>╭─────────────────────────────────────────────╮</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ demo-skill  skills/demo-skill  [unreleased] │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ L1 Metadata: 21 / 120 tokens                │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│   ████░░░░░░░░░░░░░░░░░░░░                  │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ L2 Body: 128 / 2500 tokens (20 / 300 lines) │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│   █░░░░░░░░░░░░░░░░░░░░░░░                  │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│                                             │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ L3 Progressive Disclosure  108 tokens       │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ SKILL.md                                    │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│ ╰──references/                              │</TerminalLine>
      <TerminalLine dark type="output" noWrap>│    ╰──guide.md (108 tokens)                 │</TerminalLine>
      <TerminalLine dark type="output" noWrap>╰─────────────────────────────────────────────╯</TerminalLine>
    </div>
  );

  const lintOutput = (
    <div className="px-3 py-2">
      <TerminalLine dark type="command">agore-skill lint --strict</TerminalLine>
      <TerminalLine dark type="output" tone="success">✓ No lint issues found.</TerminalLine>
    </div>
  );

  const codePanel = (code: string) => <HighlightedCode code={code} lang="yaml" />;

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero */}
      <section>
        <div className="relative overflow-hidden border-b border-border">
          <div className="surface-grid pointer-events-none absolute inset-0 opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_92%)]" aria-hidden="true" />
          <div className="relative z-10 mx-auto flex max-w-4xl flex-col items-center gap-6 px-6 pt-16 pb-12 text-center md:pt-24">
            <HeroBadge>{t.badge}</HeroBadge>
            <h1 className="display display-hero max-w-4xl">{t.heroTitle}</h1>
            <p className="max-w-2xl text-[18px] leading-[1.75] text-muted-foreground">{t.heroText}</p>
            <div className="mt-2 flex flex-wrap items-center justify-center gap-3">
              <Link href={`/${lang}/docs/reference/lint-rules`} className={brandButton}>
                {t.primaryCta}
                <ArrowRight className="size-4" aria-hidden="true" />
              </Link>
              <a href="#ci-workflow" className={outlineButton}>
                {t.secondaryCta}
              </a>
            </div>
          </div>
        </div>
      </section>

      {/* 01 · Context budget dashboard */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.budgetEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.budgetHeading}</h2>
            <p className="lede">{t.budgetLede}</p>
          </div>
          <div className="brand-panel overflow-hidden">
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-6 py-3">
              <span className="font-mono text-[13px] text-muted-foreground">{t.boardLeft}</span>
              <span className="font-mono text-[13px] text-muted-foreground">{t.boardRight}</span>
            </div>
            <div className="flex flex-col gap-5 px-6 py-5">
              {t.boardRows.map((row) => (
                <div
                  key={row.tag}
                  className="grid items-center gap-2 md:grid-cols-[minmax(0,13rem)_minmax(0,1fr)_minmax(0,1.2fr)] md:gap-6"
                >
                  <div>
                    <p className="font-mono text-[13px] font-medium tracking-[0.12em] text-brand-mint-ink uppercase dark:text-brand-mint">
                      {row.tag}
                    </p>
                    <p className="mt-0.5 font-mono text-[13px] text-muted-foreground">{row.target}</p>
                  </div>
                  <div>
                    {row.capsule ? (
                      <span className="inline-flex items-center border border-[#0A6B4A]/30 bg-brand-mint-soft px-2 py-0.5 font-mono text-[13px] leading-relaxed text-brand-mint-ink dark:border-transparent dark:bg-brand-mint-soft/40 dark:text-brand-mint">
                        {row.capsule}
                      </span>
                    ) : (
                      <>
                        <div
                          className="h-1.5 w-full overflow-hidden bg-muted"
                          role="img"
                          aria-label={`${row.tag} ${row.barLabel}`}
                        >
                          <div className="h-full bg-brand-mint" style={{ width: `${row.barPct}%` }} />
                        </div>
                        <p className="mt-1.5 font-mono text-[13px] font-medium text-muted-foreground">{row.barLabel}</p>
                      </>
                    )}
                  </div>
                  <p className="text-[15px] leading-relaxed text-muted-foreground">{row.note}</p>
                </div>
              ))}
            </div>
            <p className="border-t border-border px-6 py-3 text-[15px] leading-relaxed text-foreground/90">
              {t.boardFooter}
            </p>
          </div>
        </div>
      </section>

      {/* 02 · Static checks: demo window first, compact rules below */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-6 flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
            <div className="max-w-2xl">
              <Eyebrow>{t.checksEyebrow}</Eyebrow>
              <h2 className="h2-display">{t.checksHeading}</h2>
              <p className="lede mt-3">{t.checksLede}</p>
            </div>
            <Link
              href={`/${lang}/docs/reference/lint-rules`}
              className="inline-flex shrink-0 items-center gap-1 text-[15px] font-medium whitespace-nowrap text-brand-mint-ink underline-offset-4 hover:underline dark:text-brand-mint"
            >
              {t.checksLink}
              <ArrowUpRight className="size-4" aria-hidden="true" />
            </Link>
          </div>
          <div className="mb-8">
            <DarkWindow
              className="mx-auto max-w-4xl"
              label={zhLang ? '终端演示切换' : 'Terminal demo tabs'}
              tabs={[
                {
                  id: 'inspect',
                  label: 'agore-skill inspect',
                  hash: 'inspect',
                  code: 'agore-skill inspect',
                  content: inspectPanel,
                },
                {
                  id: 'lint-strict',
                  label: 'agore-skill lint --strict',
                  hash: 'lint-strict',
                  code: 'agore-skill lint --strict',
                  content: lintOutput,
                },
              ]}
            />
          </div>
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {t.problems.map((problem) => (
              <div
                key={problem.badge}
                className="brand-panel flex items-baseline justify-between gap-3 p-4 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-0.5 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <div className="min-w-0">
                  <h3 className="text-[15px] font-semibold">{problem.title}</h3>
                  <p className="mt-0.5 text-[15px] leading-relaxed text-muted-foreground">{problem.text}</p>
                </div>
                <span className="shrink-0 border border-border px-1.5 py-0.5 font-mono text-[13px] leading-none text-muted-foreground">
                  {problem.badge}
                </span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* 03 · CI gate */}
      <section className="bg-background scroll-mt-16">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.ciEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.ciHeading}</h2>
            <p className="lede">{t.ciLede}</p>
          </div>
          <div className="grid gap-8 lg:grid-cols-2">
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
            <DarkWindow
              className="self-start"
              label={zhLang ? 'CI 配置切换' : 'CI config tabs'}
              tabs={[
                {
                  id: 'workflow',
                  label: zhLang ? '基础门禁' : 'Workflow',
                  hash: 'ci-workflow',
                  code: ciWorkflowYaml,
                  content: codePanel(ciWorkflowYaml),
                },
                {
                  id: 'sarif',
                  label: 'SARIF',
                  hash: 'ci-sarif',
                  code: sarifYaml,
                  content: codePanel(sarifYaml),
                },
                {
                  id: 'ignore',
                  label: zhLang ? '按需忽略' : 'Ignore',
                  hash: 'ci-ignore',
                  code: ignoreYaml,
                  content: codePanel(ignoreYaml),
                },
              ]}
            />
          </div>
        </div>
      </section>

      {/* Next steps */}
      <section className="border-t border-border bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="grid gap-4 md:grid-cols-2">
            {t.nextCards.map((card) => (
              <Link
                key={card.href}
                href={`/${lang}${card.href}`}
                className="brand-panel group flex flex-col gap-2 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="font-mono text-[13px] font-medium tracking-[0.14em] text-brand-mint-ink uppercase dark:text-brand-mint">
                  {card.eyebrow}
                </span>
                <span className="inline-flex items-center gap-1 font-display text-[1.25rem] font-semibold tracking-[-0.015em]">
                  {card.title}
                  <ArrowRight className="size-4 text-brand-mint-ink transition-transform duration-200 motion-safe:group-hover:translate-x-0.5 motion-reduce:transition-none dark:text-brand-mint" aria-hidden="true" />
                </span>
                <span className="text-[15px] leading-relaxed text-muted-foreground">{card.text}</span>
              </Link>
            ))}
          </div>
        </div>
      </section>

      <SiteFooter lang={lang} />
    </main>
  );
}
