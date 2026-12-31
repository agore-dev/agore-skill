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
  nextHeading: string;
  evalTitle: string;
  evalText: string;
  evalCta: string;
  evalHref: string;
  nextCards: { title: string; desc: string; href: string }[];
};

const zh: Copy = {
  badge: '快速开始',
  heroTitle: (
    <>
      五分钟，
      <span className="inline-block">跑通检查与打包。</span>
    </>
  ),
  heroText: '单二进制离线运行，新建 Skill 或接管现有仓库均可直接开始。',
  installEyebrow: '01 · 安装',
  installHeading: '安装二进制',
  installTabs: ['Homebrew（推荐）', '源码构建'],
  verifyLine: 'agore-skill --version',
  walkEyebrow: '02 · 上手路径',
  walkHeading: '新建或接入现有仓库',
  walkText: '选择你的起点，点击步骤即可对照真实录屏。',
  tabNew: '从零新建 Skill',
  tabExisting: '接入已有仓库 / Monorepo',
  templatesHeading: '三套模板',
  templates: [
    { name: 'minimal', files: '仅 SKILL.md', usecase: '单文件规则，一屏讲清。' },
    {
      name: 'progressive',
      files: 'SKILL.md + references/',
      usecase: '入口轻盈，长文按需加载。',
      recommended: true,
    },
    {
      name: 'scripted',
      files: 'SKILL.md + references/ + scripts/',
      usecase: '随包分发脚本，权限开箱合规。',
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
    { title: '先查改动，不扫全仓', text: '用位置参数 [target...] 指定单个 Skill（inspect/lint 均支持），或在 PR 里加 --changed 只检查本次改动的目录。' },
    { title: '零风险试打快照', text: '用 --snapshot --clean 验证归档内容与文件过滤，不碰任何现有文件。' },
  ],
  existingWindowTitle: 'agore-skill — 已有仓库根目录',
  existingCommands: [
    { cmd: 'agore-skill init --yes', out: '✓ Created /path/to/repo/agore.yaml' },
    { cmd: 'agore-skill inspect alpha' },
    { cmd: 'agore-skill lint --strict --changed' },
    { cmd: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  nextHeading: '继续探索',
  evalTitle: '想验证 Skill 是否真的提效？',
  evalText: '交给 Agore Eval 做无侵入黑盒对照，量化通过率、成本与耗时变化。',
  evalCta: '前往 Agore Eval',
  evalHref: 'https://eval.agore.dev/zh',
  nextCards: [
    { title: 'Lint', desc: '三层预算、10 条规则与 CI 门禁。', href: '/lint' },
    { title: 'Release', desc: '独立 Tag 打包与多平台上架。', href: '/release' },
    { title: '参考文档', desc: 'CLI、配置、规则与发布格式。', href: '/docs' },
  ],
};

const en: Copy = {
  badge: 'QUICKSTART',
  heroTitle: 'Lint and package in five minutes.',
  heroText: 'Offline single binary—start a fresh Skill or adopt an existing monorepo.',
  installEyebrow: '01 · INSTALL',
  installHeading: 'Install the binary',
  installTabs: ['Homebrew (recommended)', 'Build from source'],
  verifyLine: 'agore-skill --version',
  walkEyebrow: '02 · WORKFLOW',
  walkHeading: 'Start fresh or adopt a repo',
  walkText: 'Choose a path and step through the live terminal previews.',
  tabNew: 'From scratch',
  tabExisting: 'Existing repo / Monorepo',
  templatesHeading: 'Three templates',
  templates: [
    { name: 'minimal', files: 'SKILL.md only', usecase: 'Single-file ruleset.' },
    {
      name: 'progressive',
      files: 'SKILL.md + references/',
      usecase: 'Lean entry, on-demand guides.',
      recommended: true,
    },
    {
      name: 'scripted',
      files: 'SKILL.md + references/ + scripts/',
      usecase: 'Bundled scripts with valid modes.',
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
    { title: 'Check what changed, not the whole repo', text: 'Target one Skill with positional [target...] arguments (supported by inspect and lint), or add --changed in PRs to check only the directories touched by the current change.' },
    { title: 'Rehearse risk-free with a snapshot', text: 'Use --snapshot --clean to verify archive contents and file filtering without touching any existing file.' },
  ],
  existingWindowTitle: 'agore-skill — existing repo root',
  existingCommands: [
    { cmd: 'agore-skill init --yes', out: '✓ Created /path/to/repo/agore.yaml' },
    { cmd: 'agore-skill inspect alpha' },
    { cmd: 'agore-skill lint --strict --changed' },
    { cmd: 'agore-skill release --skill demo-skill --snapshot --clean' },
  ],
  nextHeading: 'Next steps',
  evalTitle: 'Want to measure Skill impact?',
  evalText: 'Benchmark pass rate, cost, and latency changes with Agore Eval.',
  evalCta: 'Visit Agore Eval',
  evalHref: 'https://eval.agore.dev/en',
  nextCards: [
    { title: 'Lint', desc: 'Budgets, 10 rules, and CI gate.', href: '/lint' },
    { title: 'Release', desc: 'Scoped tags and multi-registry publishing.', href: '/release' },
    { title: 'Reference', desc: 'CLI, config, rules, and release format.', href: '/docs' },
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
    title: zhLang ? '快速开始 · 五分钟跑通检查与打包' : 'Quickstart — lint and package in five minutes',
    description: zhLang
      ? '单二进制离线运行，新建 Skill 或接管现有仓库均可直接开始。'
      : 'Offline single binary—start a fresh Skill or adopt an existing monorepo.',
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
                hash: 'new-skill',
                content: (
                  <>
                    <h3 className="h3-display mb-6 mt-2">{t.templatesHeading}</h3>
                    <div className="brand-panel mb-12 divide-y divide-border">
                      {t.templates.map((template) => (
                        <div
                          key={template.name}
                          className="flex flex-wrap items-baseline gap-x-4 gap-y-1 px-5 py-4"
                        >
                          <span className="inline-flex items-center gap-2">
                            <span className="font-mono text-[15px] font-semibold">{template.name}</span>
                            {template.recommended ? (
                              <span className="border border-[#0A6B4A]/30 bg-brand-mint-soft px-1.5 py-0.5 font-mono text-[13px] leading-none text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                                {zhLang ? '推荐' : 'Recommended'}
                              </span>
                            ) : null}
                          </span>
                          <span className="font-mono text-[13px] text-muted-foreground">{template.files}</span>
                          <span className="text-[15px] leading-relaxed text-muted-foreground">{template.usecase}</span>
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
          <h2 className="h2-display mb-10">{t.nextHeading}</h2>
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
                className="brand-panel group flex flex-col gap-1.5 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="inline-flex items-center gap-1 text-[15px] font-semibold text-foreground/90">
                  {card.title}
                  <ArrowRight className="size-4 shrink-0 text-brand-mint-ink transition-transform duration-200 motion-safe:group-hover:translate-x-0.5 motion-reduce:transition-none dark:text-brand-mint" aria-hidden="true" />
                </span>
                <span className="text-[15px] leading-relaxed text-muted-foreground">{card.desc}</span>
              </Link>
            ))}
          </div>
        </div>
      </section>

      <SiteFooter lang={lang} />
    </main>
  );
}
