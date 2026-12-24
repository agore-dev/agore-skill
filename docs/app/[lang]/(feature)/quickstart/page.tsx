import Link from 'next/link';
import type { Metadata } from 'next';
import { ArrowRight, ArrowUpRight, FlaskConical } from 'lucide-react';
import { VhsDemo } from '@/components/vhs-demo';
import { TerminalLine } from '@/components/terminal';
import { DarkWindow } from '@/components/agore/dark-window';
import { HashTabs } from '@/components/agore/hash-tabs';
import { HighlightedCode } from '@/components/agore/highlighted-code';
import { StepWalkthrough, type WalkthroughStep } from '@/components/agore/step-walkthrough';
import { SiteFooter } from '@/components/agore/site-footer';
import { HeroBadge } from '@/components/agore/hero-badge';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: React.ReactNode;
  heroText: string;
  installEyebrow: string;
  installHeading: string;
  installTabs: [string, string];
  verifyLine: string;
  walkEyebrow: string;
  walkHeading: string;
  walkText: string;
  tabNew: string;
  tabExisting: string;
  templatesHeading: string;
  templates: { name: string; files: string; usecase: string; recommended?: boolean }[];
  stepsHeading: string;
  steps: { id: string; title: string; command: string }[];
  existingSteps: { title: string; text: string }[];
  existingWindowTitle: string;
  existingCommands: { cmd: string; out?: string }[];
  nextEyebrow: string;
  nextHeading: string;
  evalTitle: string;
  evalText: string;
  evalCta: string;
  evalHref: string;
  nextCards: { title: string; href: string }[];
};

const zh: Copy = {
  badge: 'QUICKSTART',
  heroTitle: '五分钟，给你的 Skill 仓库搭好工程流水线。',
  heroText:
    '单二进制离线运行，零运行时依赖。无论是从零建一个开箱过检的新 Skill，还是零改造接管团队现有的 Monorepo，都可以直接跑通检查与打包。',
  installEyebrow: '第 1 步 · 安装',
  installHeading: '一条命令装好，除了 Git 零依赖。',
  installTabs: ['Homebrew（推荐）', '源码构建'],
  verifyLine: 'agore-skill --version',
  walkEyebrow: '第 2 步 · 上手流程',
  walkHeading: '从空目录起步，或者直接接入已有仓库。',
  walkText: '两条路径共用同一套命令，按你的场景选一个开始。',
  tabNew: '从零新建 Skill',
  tabExisting: '接入已有仓库 / Monorepo',
  templatesHeading: '三套开箱即用的模板',
  templates: [
    { name: 'minimal', files: '仅 SKILL.md', usecase: '简短规则，一屏就能讲清楚时选它。' },
    {
      name: 'progressive',
      files: 'SKILL.md + references/guide.md',
      usecase: '入口保持轻盈，把长篇说明放进参考文件按需加载。',
      recommended: true,
    },
    {
      name: 'scripted',
      files: 'SKILL.md + references/ + scripts/run.sh',
      usecase: '需要随 Skill 一起分发可执行脚本时选它，权限与 shebang 开箱合规。',
    },
  ],
  stepsHeading: '六步跑通完整流程',
  steps: [
    { id: 'repo', title: '初始化仓库', command: 'mkdir demo-repo && cd demo-repo && git init -b main' },
    { id: 'init', title: '生成工作区配置 (init)', command: 'agore-skill init --yes' },
    {
      id: 'create',
      title: '创建 Skill (create)',
      command: 'agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."',
    },
    { id: 'inspect', title: '查看上下文预算 (inspect)', command: 'agore-skill inspect' },
    { id: 'lint', title: '运行严格检查 (lint --strict)', command: 'agore-skill lint --strict' },
    { id: 'release', title: '打包本地快照 (release --snapshot)', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  existingSteps: [
    { title: '无需改动目录结构', text: '在仓库根目录跑 agore-skill init，单 Skill 仓和多 Skill Monorepo 自动共用同一套发现规则，无需配置 mode。' },
    { title: '先查改动，不扫全仓', text: '用 --skill 指定单个 Skill，或在 PR 里加 --changed 只检查本次改动的目录。' },
    { title: '零风险试打快照', text: '用 --snapshot --clean 验证归档内容与文件过滤，不碰任何现有文件。' },
  ],
  existingWindowTitle: 'agore-skill — 已有仓库根目录',
  existingCommands: [
    { cmd: 'agore-skill init --yes', out: '✓ Created /path/to/repo/agore.yaml' },
    { cmd: 'agore-skill inspect alpha' },
    { cmd: 'agore-skill lint --strict --changed' },
    { cmd: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  nextEyebrow: '继续探索',
  nextHeading: '跑通本地闭环之后，还可以做什么？',
  evalTitle: '给写好的 Skill 做效果评测 → Agore Eval',
  evalText:
    '想验证修改 Skill 之后，Agent 的任务成功率有没有真正提升？把写好的 Skill 交给同系列的 Agore Eval 做无侵入黑盒对比。',
  evalCta: '前往 Agore Eval',
  evalHref: 'https://eval.agore.dev/zh',
  nextCards: [
    { title: '深入 Lint 与 CI 门禁', href: '/lint' },
    { title: '了解 Release 发版流程', href: '/release' },
    { title: '查阅完整技术参考', href: '/docs' },
  ],
};

const en: Copy = {
  badge: 'QUICKSTART',
  heroTitle: 'Set up a real Skill workflow in five minutes.',
  heroText:
    'One offline binary with zero runtime dependencies. Scaffold a lint-clean Skill from scratch or adopt an existing monorepo without rearranging a single folder.',
  installEyebrow: 'STEP 1 · INSTALL',
  installHeading: 'Install once—no runtime besides Git.',
  installTabs: ['Homebrew (recommended)', 'Build from source'],
  verifyLine: 'agore-skill --version',
  walkEyebrow: 'STEP 2 · WALKTHROUGH',
  walkHeading: 'Start fresh, or adopt an existing repository.',
  walkText: 'Both paths share the same commands — pick the scenario that fits you.',
  tabNew: 'From scratch',
  tabExisting: 'Existing repo / Monorepo',
  templatesHeading: 'Three templates, ready out of the box',
  templates: [
    { name: 'minimal', files: 'SKILL.md only', usecase: 'Pick it for short rules that fit on one screen.' },
    {
      name: 'progressive',
      files: 'SKILL.md + references/guide.md',
      usecase: 'Keep the entry lean and load long-form guides on demand.',
      recommended: true,
    },
    {
      name: 'scripted',
      files: 'SKILL.md + references/ + scripts/run.sh',
      usecase: 'Choose it to ship an executable script — permissions and shebang included.',
    },
  ],
  stepsHeading: 'Six steps to a full run',
  steps: [
    { id: 'repo', title: 'Initialize the repository', command: 'mkdir demo-repo && cd demo-repo && git init -b main' },
    { id: 'init', title: 'Scaffold the workspace (init)', command: 'agore-skill init --yes' },
    {
      id: 'create',
      title: 'Create the Skill (create)',
      command: 'agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."',
    },
    { id: 'inspect', title: 'Inspect the context budget (inspect)', command: 'agore-skill inspect' },
    { id: 'lint', title: 'Run the strict checks (lint --strict)', command: 'agore-skill lint --strict' },
    { id: 'release', title: 'Package a local snapshot (release --snapshot)', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  existingSteps: [
    { title: 'No directory reshuffling', text: 'Run agore-skill init at the repository root: single-skill repos and multi-skill monorepos share the same discovery rules, with no mode field to configure.' },
    { title: 'Check what changed, not the whole repo', text: 'Target one Skill with --skill, or add --changed in PRs to check only the directories touched by the current change.' },
    { title: 'Rehearse risk-free with a snapshot', text: 'Use --snapshot --clean to verify archive contents and file filtering without touching any existing file.' },
  ],
  existingWindowTitle: 'agore-skill — existing repo root',
  existingCommands: [
    { cmd: 'agore-skill init --yes', out: '✓ Created /path/to/repo/agore.yaml' },
    { cmd: 'agore-skill inspect alpha' },
    { cmd: 'agore-skill lint --strict --changed' },
    { cmd: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  nextEyebrow: 'NEXT STEPS',
  nextHeading: 'Ready to go further?',
  evalTitle: 'Evaluate your Skills with Agore Eval →',
  evalText:
    'Wondering whether your edit actually improved task success rates? Hand the Skill to Agore Eval, the sibling CLI that runs non-intrusive black-box comparisons.',
  evalCta: 'Visit Agore Eval',
  evalHref: 'https://eval.agore.dev/en',
  nextCards: [
    { title: 'Dig into Lint & CI gates', href: '/lint' },
    { title: 'See how Release works', href: '/release' },
    { title: 'Browse the full reference', href: '/docs' },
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

export function generateStaticParams() {
  return [{ lang: 'en' }, { lang: 'zh' }];
}

export async function generateMetadata(props: { params: Promise<{ lang: string }> }): Promise<Metadata> {
  const { lang } = await props.params;
  const zhLang = lang === 'zh';
  return {
    title: zhLang ? '快速开始 · 五分钟搭好 Skill 工程流水线' : 'Quickstart — a real Skill workflow in five minutes',
    description: zhLang
      ? '单二进制离线运行，零运行时依赖。无论是从零建一个开箱过检的新 Skill，还是零改造接管团队现有的 Monorepo，都可以直接跑通检查与打包。'
      : 'One offline binary with zero runtime dependencies. Scaffold a lint-clean Skill from scratch or adopt an existing monorepo without rearranging a single folder.',
    alternates: {
      canonical: `/${lang}/quickstart`,
      languages: { en: '/en/quickstart', zh: '/zh/quickstart', 'x-default': '/en/quickstart' },
    },
  };
}

const homebrewCode = `brew install agore-dev/tap/agore-skill
agore-skill --version`;

const sourceCode = `git clone https://github.com/agore-dev/agore-skill.git
cd agore-skill
mise install
mise run build
export PATH="$PWD/bin:$PATH"
agore-skill --version`;

const stepDemos: Record<string, { zh: string; en: string }> = {
  init: {
    zh: '终端录屏：agore-skill init --yes 在空仓库中运行，打印绿色的 Created agore.yaml，并生成 .gitignore 与 CI 工作流。',
    en: 'Terminal recording: agore-skill init --yes writes agore.yaml, .gitignore and the CI workflow in an empty repo.',
  },
  create: {
    zh: '终端录屏：agore-skill create 生成 skills/demo-skill，打印绿色的 Created 行与文件列表。',
    en: 'Terminal recording: agore-skill create scaffolds skills/demo-skill and prints the green Created line with the file list.',
  },
  inspect: {
    zh: '终端录屏：agore-skill inspect 渲染预算面板，包含进度条与渐进式披露树。',
    en: 'Terminal recording: agore-skill inspect renders the budget panel with progress bars and the disclosure tree.',
  },
  lint: {
    zh: '终端录屏：agore-skill lint --strict 运行并打印一行绿色的 No lint issues found。',
    en: 'Terminal recording: agore-skill lint --strict prints the green No lint issues found line.',
  },
  release: {
    zh: '终端录屏：快照发布把 Skill 打包为 v0.0.0-snapshot，在 dist/ 输出 zip、tar.gz、校验和与 changelog。',
    en: 'Terminal recording: the snapshot release bundles the skill as v0.0.0-snapshot into dist/ with zip, tar.gz, checksums and changelog.',
  },
};

export default async function QuickstartPage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;
  const zhLang = lang === 'zh';

  const installCode = (code: string) => <HighlightedCode code={code} lang="bash" />;

  const stepPreview = (step: Copy['steps'][number]): React.ReactNode => {
    if (step.id === 'repo') {
      return (
        <div className="overflow-hidden rounded-lg border border-[#2A2F3B] bg-[#111318] shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]">
          <div className="px-3 py-2">
            <TerminalLine dark type="command">
              {step.command}
            </TerminalLine>
            <TerminalLine dark type="output" tone="muted">
              Initialized empty Git repository in /path/to/demo-repo/.git/
            </TerminalLine>
          </div>
        </div>
      );
    }
    const demo = stepDemos[step.id];
    return (
      <VhsDemo
        name={`workflow-${step.id}`}
        caption={step.title}
        alt={zhLang ? demo.zh : demo.en}
        className="mb-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
      />
    );
  };

  const walkthroughSteps: WalkthroughStep[] = t.steps.map((step) => ({
    id: step.id,
    title: step.title,
    command: step.command,
    preview: stepPreview(step),
  }));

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
          </div>
        </div>
      </section>

      {/* 01 · Install */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.installEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.installHeading}</h2>
          </div>
          <DarkWindow
            className="mx-auto max-w-3xl"
            label={zhLang ? '安装方式切换' : 'Install method tabs'}
            tabs={[
              {
                id: 'homebrew',
                label: t.installTabs[0],
                hash: 'install-homebrew',
                code: homebrewCode,
                content: installCode(homebrewCode),
              },
              {
                id: 'source',
                label: t.installTabs[1],
                hash: 'install-source',
                code: sourceCode,
                content: installCode(sourceCode),
              },
            ]}
          />
        </div>
      </section>

      {/* 02 · Walkthrough */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.walkEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.walkHeading}</h2>
            <p className="lede">{t.walkText}</p>
          </div>
          <HashTabs
            className="my-0"
            label={zhLang ? '上手路径切换' : 'Walkthrough scenarios'}
            tabs={[
              {
                id: 'new',
                label: t.tabNew,
                hash: 'new-repo',
                content: (
                  <>
                    <h3 className="h3-display mb-6 mt-2">{t.templatesHeading}</h3>
                    <div className="grid gap-4 md:grid-cols-3">
                      {t.templates.map((template) => (
                        <div
                          key={template.name}
                          className={cn(
                            'brand-panel flex flex-col gap-3 p-6',
                            template.recommended && 'border-l-2 border-l-brand-mint',
                          )}
                        >
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-mono text-[15px] font-semibold">{template.name}</span>
                            {template.recommended ? (
                              <span className="border border-[#0A6B4A]/30 bg-brand-mint-soft px-1.5 py-0.5 font-mono text-[13px] leading-none text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                                {zhLang ? '推荐' : 'recommended'}
                              </span>
                            ) : null}
                          </div>
                          <p className="font-mono text-[13px] leading-relaxed text-muted-foreground">{template.files}</p>
                          <p className="text-[15px] leading-relaxed text-muted-foreground">{template.usecase}</p>
                        </div>
                      ))}
                    </div>
                    <h3 className="h3-display mb-6 mt-12">{t.stepsHeading}</h3>
                    <StepWalkthrough
                      steps={walkthroughSteps}
                      label={zhLang ? '快速开始步骤' : 'Quickstart steps'}
                      defaultStep={3}
                    />
                  </>
                ),
              },
              {
                id: 'existing',
                label: t.tabExisting,
                hash: 'existing-repo',
                content: (
                  <div className="grid gap-8 lg:grid-cols-2">
                    <ol className="flex flex-col gap-3">
                      {t.existingSteps.map((step, index) => (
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
                    <div className="overflow-hidden rounded-lg border border-[#2A2F3B] bg-[#111318] self-start shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]">
                      <div className="border-b border-[#2A2F3B] bg-[#181B22] px-3 py-2">
                        <span className="font-mono text-[13px] text-[#9BA3B0]">{t.existingWindowTitle}</span>
                      </div>
                      <div className="px-3 py-2">
                        {t.existingCommands.map((line) => (
                          <div key={line.cmd}>
                            <TerminalLine dark type="command">
                              {line.cmd}
                            </TerminalLine>
                            {line.out ? (
                              <TerminalLine dark type="output" tone="success">
                                {line.out}
                              </TerminalLine>
                            ) : null}
                          </div>
                        ))}
                      </div>
                    </div>
                  </div>
                ),
              },
            ]}
          />
        </div>
      </section>

      {/* 03 · Next steps */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.nextEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.nextHeading}</h2>
          </div>
          <div className="brand-panel mb-6 flex flex-col gap-4 border-l-2 border-l-brand-mint p-6 md:flex-row md:items-center md:justify-between">
            <div className="flex items-start gap-4">
              <FlaskConical className="mt-1 size-5 shrink-0 text-brand-mint-ink dark:text-brand-mint" aria-hidden="true" />
              <div>
                <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{t.evalTitle}</h3>
                <p className="mt-2 max-w-2xl text-[15px] leading-relaxed text-muted-foreground">{t.evalText}</p>
              </div>
            </div>
            <a
              href={t.evalHref}
              target="_blank"
              rel="noreferrer"
              className="inline-flex h-11 shrink-0 items-center gap-2 border border-[#0A6B4A]/20 bg-brand-mint px-6 text-[15px] font-semibold text-[#07241A] shadow-[0_1px_2px_rgba(17,19,24,0.08)] transition-colors hover:bg-[#57d6a8] motion-safe:active:translate-y-px"
            >
              {t.evalCta}
              <ArrowUpRight className="size-4" aria-hidden="true" />
            </a>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.nextCards.map((card) => (
              <Link
                key={card.href}
                href={`/${lang}${card.href}`}
                className="brand-panel group flex items-center justify-between gap-2 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="text-[15px] font-semibold text-foreground/90">{card.title}</span>
                <ArrowRight className="size-4 shrink-0 text-brand-mint-ink transition-transform duration-200 motion-safe:group-hover:translate-x-0.5 motion-reduce:transition-none dark:text-brand-mint" aria-hidden="true" />
              </Link>
            ))}
          </div>
        </div>
      </section>

      <SiteFooter lang={lang} />
    </main>
  );
}
