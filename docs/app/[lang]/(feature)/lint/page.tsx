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
  heroText: string;
  primaryCta: string;
  secondaryCta: string;
  budgetEyebrow: string;
  budgetHeading: string;
  budgetLede: string;
  layers: {
    tag: string;
    title: string;
    budget: string;
    barPct: number;
    barLabel: string;
    text: string;
  }[];
  budgetNote: string;
  checksEyebrow: string;
  checksHeading: string;
  checksLede: string;
  checksLink: string;
  problems: { badge: string; title: string; text: string }[];
  actionEyebrow: string;
  actionHeading: string;
  actionLede: string;
  actionCaption: string;
  ciEyebrow: string;
  ciHeading: string;
  ciLede: string;
  ciSteps: { title: string; text: string }[];
  nextTitle: string;
  nextSteps: { title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'LINT',
  heroTitle: '少烧上下文，让 Agent 真正调得到你的 Skill。',
  heroText:
    '写 Skill 最隐蔽的损耗，是冗长说明一直在白占上下文、触发词太模糊导致 Agent 从不调用，或者把本机路径和密钥误提交进仓库。一条离线命令，在提 PR 前全部替你兜住。',
  primaryCta: '查看全部 10 条规则',
  secondaryCta: '接入 CI 门禁',
  budgetEyebrow: '上下文预算',
  budgetHeading: '把 Token 留给干活，而不是读说明书。',
  budgetLede:
    'Agent 并不会把仓库里的所有文件一股脑塞进对话，而是分三层读取。把每一层的体积控制住，模型才不会还没干活就先丢了注意力。',
  layers: [
    {
      tag: 'L1 · 始终加载',
      title: '名称与简介',
      budget: '默认 ≤ 120 tokens',
      barPct: 18,
      barLabel: '21 / 120 tokens',
      text: '只要 Agent 扫过技能列表，这段 frontmatter 就会一直留在上下文里。写得越凝练，越不拖累日常对话。',
    },
    {
      tag: 'L2 · 触发时加载',
      title: 'SKILL.md 正文',
      budget: '默认 ≤ 2500 tokens / 300 行',
      barPct: 5,
      barLabel: '128 / 2500 tokens',
      text: '真正命中该 Skill 时才读入。正文只留核心流程与判断，长篇示例和手册顺手放进下一层。',
    },
    {
      tag: 'L3 · 按需读取',
      title: '参考资料与脚本',
      budget: '按需消耗，不占入口预算',
      barPct: 34,
      barLabel: '108 tokens',
      text: '放在 references/、scripts/ 和 assets/ 里的细节资料，只有 Agent 真正翻到时才计入开销。',
    },
  ],
  budgetNote: '超预算默认只是提醒，不会强行卡死你的本地草稿；合并到主干前，加上 --strict 即可升级为硬门禁。',
  checksEyebrow: '静态检查',
  checksHeading: '不必靠肉眼挑刺，五类高频坑自动拦截。',
  checksLede:
    'agore-skill lint 全部在本地离线运行，每次检查结果完全一致；对命名规范、脚本权限这类确定性小错，加个 --fix 就能安全自动修好。',
  checksLink: '查看 10 条规则与报错详情',
  problems: [
    { badge: 'SPEC-001–003', title: '元数据与格式', text: '确保 SKILL.md 存在、frontmatter 字段拼写正确，并且名称与所在目录完全对得上。' },
    { badge: 'LAYOUT-001', title: '目录层级', text: '避免把文件藏进过深的嵌套目录里，保证下游工具开箱就能发现完整结构。' },
    { badge: 'TRIG-001', title: '触发词清晰度', text: '提醒你把“什么时候该调用这个 Skill”说清楚，避免描述太短导致 Agent 从不触发。' },
    { badge: 'CTX-001–003', title: '上下文体积与悬空引用', text: '发现超预算的长文、指向不存在文件的断链，以及没人引用的孤立脚本或文档。' },
    { badge: 'SEC-001–002', title: '敏感信息与脚本安全', text: '拦住误提交的密钥和本机绝对路径，顺手检查可执行脚本是否带齐 shebang 与执行权限。' },
  ],
  actionEyebrow: '实景预览',
  actionHeading: '本地一眼看清开销与问题。',
  actionLede: '切换下方标签，查看真实 CLI 录制效果。',
  actionCaption: '输出取自真实 CLI 运行，未做任何模拟。',
  ciEyebrow: 'CI 集成',
  ciHeading: '只检查改动到的 Skill，把提示标在 PR 每一行。',
  ciLede:
    '不用自己拼装下载脚本。直接引用官方 GitHub Action，每次提 PR 自动按 --changed 增量校验，并可输出 SARIF 报告让 GitHub 代码扫描逐行标注。',
  ciSteps: [
    { title: '拉取历史以便增量比对', text: '在 checkout 时加上 fetch-depth: 0，--changed 就能精准定位这次 PR 改了哪些 Skill。' },
    { title: '运行官方 Action', text: '直接调用仓库提供的 GitHub Action，自动校验二进制校验和并执行严格检查。' },
    { title: '上传 SARIF 或按需忽略', text: '加上 --sarif 让警告直接落在代码行上；遇到特例可在 agore.yaml 的 skill.lint.ignore 中单独放行。' },
  ],
  nextTitle: '质量门禁之后',
  nextSteps: [
    { title: '下一步：Release', text: '不改 SKILL.md 正文，靠 Git Tag 完成可复现发布。', href: '/release' },
    { title: '查阅 CLI 与规则参考', text: '查看完整命令行参数、退出码与 10 条规则细节。', href: '/docs/reference/lint-rules' },
  ],
};

const en: Copy = {
  badge: 'LINT',
  heroTitle: 'Spend fewer tokens—and make sure agents actually trigger your Skill.',
  heroText:
    'The costliest Skill bugs stay silent: bloated metadata burns tokens on every turn, vague descriptions stop agents from triggering, and stray local paths leak into repos. One offline check catches all of them before merge.',
  primaryCta: 'See all 10 rules',
  secondaryCta: 'Wire up CI gates',
  budgetEyebrow: 'CONTEXT BUDGET',
  budgetHeading: 'Save the context window for real work.',
  budgetLede:
    "Agents don't read your entire Skill folder at once—they load it in three stages. Keeping each layer lean preserves attention for the actual task.",
  layers: [
    {
      tag: 'L1 · ALWAYS LOADED',
      title: 'Name & Description',
      budget: 'Default ≤ 120 tokens',
      barPct: 18,
      barLabel: '21 / 120 tokens',
      text: 'Stays in context whenever an agent lists available Skills. Keep it crisp so it never taxes every turn.',
    },
    {
      tag: 'L2 · LOADED ON TRIGGER',
      title: 'SKILL.md Body',
      budget: 'Default ≤ 2,500 tokens / 300 lines',
      barPct: 5,
      barLabel: '128 / 2,500 tokens',
      text: 'Loaded only when the Skill activates. Focus on workflow and decisions; move long manuals down a layer.',
    },
    {
      tag: 'L3 · ON DEMAND',
      title: 'References & Scripts',
      budget: 'Loaded only when referenced',
      barPct: 34,
      barLabel: '108 tokens',
      text: "Detailed guides, scripts, and assets under references/, scripts/, and assets/ cost nothing until explicitly opened.",
    },
  ],
  budgetNote: 'Budget checks warn by default so drafts keep moving; add --strict in CI to turn warnings into hard gates.',
  checksEyebrow: 'STATIC CHECKS',
  checksHeading: 'Catch five classes of Skill bugs automatically.',
  checksLede:
    'agore-skill lint runs completely offline with repeatable results. Safe mechanical fixes—like frontmatter key typos and script permissions—can be applied automatically with --fix.',
  checksLink: 'See all 10 rules and their messages',
  problems: [
    { badge: 'SPEC-001–003', title: 'Metadata & formatting', text: 'Ensures SKILL.md exists, frontmatter fields are valid, and the Skill name matches its directory.' },
    { badge: 'LAYOUT-001', title: 'Directory layout', text: 'Prevents overly deep folder nesting so downstream agents and installers discover files reliably.' },
    { badge: 'TRIG-001', title: 'Trigger clarity', text: 'Flags descriptions that are too brief or lack clear trigger cues, so agents actually know when to invoke your Skill.' },
    { badge: 'CTX-001–003', title: 'Context size & dangling references', text: 'Catches oversized prompts, broken links to references/, and orphaned files nobody points to.' },
    { badge: 'SEC-001–002', title: 'Secrets & script safety', text: 'Blocks accidental secrets or hardcoded local paths, and checks that scripts carry a shebang and executable bit.' },
  ],
  actionEyebrow: 'IN ACTION',
  actionHeading: 'See context cost and diagnostics at a glance.',
  actionLede: 'Switch tabs below to inspect real CLI recordings.',
  actionCaption: 'Captured from real CLI runs — nothing mocked.',
  ciEyebrow: 'CI INTEGRATION',
  ciHeading: 'Check only changed Skills and annotate PR diffs inline.',
  ciLede:
    'Skip custom install scripts. Use the official GitHub Action to lint changed Skills on every PR and upload SARIF annotations straight to the diff.',
  ciSteps: [
    { title: 'Fetch history for incremental diffs', text: 'Check out with fetch-depth: 0 so --changed can pinpoint exactly which Skills this PR touches.' },
    { title: 'Run the official Action', text: 'Call the GitHub Action from this repository; it verifies the binary checksum and runs the strict checks.' },
    { title: 'Upload SARIF or ignore on demand', text: 'Add --sarif to land warnings on the changed lines; one-off cases can be allowed via skill.lint.ignore in agore.yaml.' },
  ],
  nextTitle: 'After the gate',
  nextSteps: [
    { title: 'Next: Release', text: 'Reproducible releases from Git tags, without touching SKILL.md.', href: '/release' },
    { title: 'CLI & rule reference', text: 'Full command-line flags, exit codes and the ten rules in detail.', href: '/docs/reference/lint-rules' },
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
    title: zhLang ? 'Lint · 少烧上下文，让 Agent 真正调得到你的 Skill' : 'Lint — spend fewer tokens and get your Skill triggered',
    description: zhLang
      ? '写 Skill 最隐蔽的损耗，是冗长说明一直在白占上下文、触发词太模糊导致 Agent 从不调用，或者把本机路径和密钥误提交进仓库。一条离线命令，在提 PR 前全部替你兜住。'
      : 'The costliest Skill bugs stay silent: bloated metadata burns tokens on every turn, vague descriptions stop agents from triggering, and stray local paths leak into repos. One offline check catches all of them before merge.',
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
      - uses: agore-dev/agore-skill@v0.4.0
        with:
          args: lint --strict --changed`;

const sarifYaml = `# .github/workflows/agore-skill.yml
permissions:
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
              <a href="#ci" className={outlineButton}>
                {t.secondaryCta}
              </a>
            </div>
          </div>
        </div>
      </section>

      {/* 01 · Context budget */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.budgetEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.budgetHeading}</h2>
            <p className="lede">{t.budgetLede}</p>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.layers.map((layer) => (
              <div
                key={layer.tag}
                className="brand-panel flex flex-col gap-4 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <div>
                  <p className="font-mono text-[13px] font-medium tracking-[0.14em] text-brand-mint-ink uppercase dark:text-brand-mint">
                    {layer.tag}
                  </p>
                  <h3 className="mt-2 font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{layer.title}</h3>
                </div>
                <div>
                  <div
                    className="h-1.5 w-full overflow-hidden bg-muted"
                    role="img"
                    aria-label={`${layer.tag} ${layer.barLabel}`}
                  >
                    <div className="h-full bg-brand-mint" style={{ width: `${layer.barPct}%` }} />
                  </div>
                  <p className="mt-2 font-mono text-[13px] font-medium text-muted-foreground">{layer.budget}</p>
                </div>
                <p className="text-[15px] leading-7 text-muted-foreground">{layer.text}</p>
              </div>
            ))}
          </div>
          <p className="mt-4 border-l-2 border-l-brand-mint bg-brand-mint-soft/60 px-4 py-3 text-[15px] leading-relaxed text-foreground/90 dark:bg-brand-mint-soft/20">
            {t.budgetNote}
          </p>
        </div>
      </section>

      {/* 02 · Static checks */}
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
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {t.problems.map((problem) => (
              <div
                key={problem.badge}
                className="brand-panel flex flex-col gap-3 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <div className="flex items-start justify-between gap-3">
                  <h3 className="text-[15px] font-semibold">{problem.title}</h3>
                  <span className="shrink-0 border border-border px-1.5 py-0.5 font-mono text-[13px] leading-none text-muted-foreground">
                    {problem.badge}
                  </span>
                </div>
                <p className="text-[15px] leading-7 text-foreground/90">{problem.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* 03 · In action: single tabbed demo window */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col items-center gap-3 text-center">
            <Eyebrow>{t.actionEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.actionHeading}</h2>
            <p className="lede mx-auto">{t.actionLede}</p>
          </div>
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
                id: 'lint',
                label: 'agore-skill lint --strict',
                hash: 'lint',
                code: 'agore-skill lint --strict',
                content: lintOutput,
              },
            ]}
          />
          <p className="mt-3 text-center text-[15px] text-muted-foreground">{t.actionCaption}</p>
        </div>
      </section>

      {/* 04 · CI integration */}
      <section id="ci" className="border-t border-border bg-secondary/35 scroll-mt-16">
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
                    {index + 1}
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
                  label: zhLang ? '基础门禁 (.github/workflows)' : 'Basic gate (.github/workflows)',
                  hash: 'ci-action',
                  code: ciWorkflowYaml,
                  content: codePanel(ciWorkflowYaml),
                },
                {
                  id: 'sarif',
                  label: zhLang ? 'SARIF 逐行标注' : 'SARIF annotations',
                  hash: 'ci-sarif',
                  code: sarifYaml,
                  content: codePanel(sarifYaml),
                },
                {
                  id: 'ignore',
                  label: zhLang ? '按需忽略 (agore.yaml)' : 'Ignore rules (agore.yaml)',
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
