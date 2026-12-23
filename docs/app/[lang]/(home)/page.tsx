import Link from 'next/link';
import type { Metadata } from 'next';
import {
  BookOpen,
  ChevronRight,
  FileCheck,
  Gauge,
  Unplug,
} from 'lucide-react';
import { NumberTicker } from '@/components/magicui/number-ticker';
import { CopyCommand } from '@/components/copy-command';
import { AgoreLiveTerminal } from '@/components/agore/agore-live-terminal';
import { LifecycleFlow } from '@/components/lifecycle-flow';
import { DemoTabs } from '@/components/demo-tabs';
import { AgoreFooter } from '@/components/agore/agore-footer';
import { installCommand } from '@/lib/shared';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: [string, string];
  heroText: string;
  readTutorial: string;
  browseDocs: string;
  stats: { value: number; label: string; hint: string }[];
  principlesEyebrow: string;
  principlesHeading: React.ReactNode;
  principles: { title: string; text: string; href: string; linkLabel: string }[];
  lifecycleEyebrow: string;
  lifecycleHeading: React.ReactNode;
  lifecycleText: string;
  seeItEyebrow: string;
  seeItHeading: React.ReactNode;
  seeItText: string;
  ctaHeading: React.ReactNode;
  ctaText: string;
  footerQuickstart: string;
  footerDocs: string;
  footerCli: string;
  footerContributing: string;
  footerGitHub: string;
  footerHub: string;
  footerEval: string;
};

const principleIcons = [FileCheck, Gauge, Unplug];

const en: Copy = {
  badge: 'The production side of Agent Skills',
  heroTitle: ['Ship Agent Skills', 'like software'],
  heroText:
    'One CLI covering the whole Skill development lifecycle, designed with care for developer experience.',
  readTutorial: 'Quickstart',
  browseDocs: 'Read the docs',
  stats: [
    { value: 5, label: 'commands', hint: 'one lifecycle' },
    { value: 10, label: 'lint rules', hint: 'deterministic' },
    { value: 3, label: 'templates', hint: 'minimal · progressive · scripted' },
    { value: 2, label: 'bundle formats', hint: 'zip + tar.gz' },
  ],
  principlesEyebrow: 'Design promises',
  principlesHeading: 'Three hard problems, three promises',
  principles: [
    {
      title: 'Make quality measurable',
      text: 'Codify common mistakes as lint rules, catch them before release, with first-class GitHub SARIF integration.',
      href: '/docs/concepts/context-and-discovery',
      linkLabel: 'Why',
    },
    {
      title: 'Make builds reproducible',
      text: 'Codify the whole Skill development lifecycle, so your workflow stays consistent at every moment.',
      href: '/docs/concepts/git-tag-versioning',
      linkLabel: 'Why',
    },
    {
      title: 'Build once, publish anywhere',
      text: 'Author a Skill once and publish it to multiple upstreams with a single command, putting your work in front of more developers.',
      href: '/docs/concepts/boundary',
      linkLabel: 'Why',
    },
  ],
  lifecycleEyebrow: 'Lifecycle',
  lifecycleHeading: 'From init to release in one pipeline',
  lifecycleText: 'Five core commands move a Skill from setup to release; evaluation lives in the standalone agore-eval CLI.',
  seeItEyebrow: 'Demo',
  seeItHeading: 'One real recording per command',
  seeItText:
    'Every recording is rendered by VHS from a tape script, never mocked.',
  ctaHeading: 'Ship your first Skill today.',
  ctaText: 'One command to install, one quickstart to walk the full path, and your repository earns its first release tag.',
  footerQuickstart: 'Quickstart',
  footerDocs: 'Docs',
  footerCli: 'CLI Reference',
  footerContributing: 'Contributing',
  footerGitHub: 'GitHub',
  footerHub: 'agore.dev',
  footerEval: 'agore-eval',
};

const zh: Copy = {
  badge: 'Agent Skills 的生产端工具',
  heroTitle: ['像发布软件一样', '发布 Agent Skills'],
  heroText: '一个 CLI 覆盖 Skill 开发的完整生命周期，为开发者体验而精心设计。',
  readTutorial: '快速开始',
  browseDocs: '查看文档',
  stats: [
    { value: 6, label: '个命令', hint: '一条生命周期' },
    { value: 10, label: '条 Lint 规则', hint: '离线确定性检查' },
    { value: 3, label: '套模板', hint: 'minimal · progressive · scripted' },
    { value: 2, label: '种归档格式', hint: 'zip + tar.gz' },
  ],
  principlesEyebrow: '设计承诺',
  principlesHeading: (
    <>
      <span className="inline-block">三个根本问题，</span><wbr />
      <span className="inline-block">三条设计承诺</span>
    </>
  ),
  principles: [
    {
      title: '让质量可以被度量',
      text: '将常犯的错误固化为 Lint 规则，在发布前发现问题，原生支持 GitHub SARIF 集成。',
      href: '/docs/concepts/context-and-discovery',
      linkLabel: '了解原理',
    },
    {
      title: '让构建可以被复现',
      text: '将 Skill 开发生命周期代码化，让你的工作流在任何时刻都保持一致。',
      href: '/docs/concepts/git-tag-versioning',
      linkLabel: '了解原理',
    },
    {
      title: '一次构建，处处发布',
      text: '只需编写一次 Skill，一键即可发布到多个上游，让更多开发者看见你的贡献。',
      href: '/docs/concepts/boundary',
      linkLabel: '了解原理',
    },
  ],
  lifecycleEyebrow: '生命周期',
  lifecycleHeading: (
    <>
      <span className="inline-block">一条流水线</span><wbr />
      <span className="inline-block">跑通初始化到发布</span>
    </>
  ),
  lifecycleText: '五个核心命令把 Skill 从建仓送到发布；评测由独立的 agore-eval CLI 提供。',
  seeItEyebrow: '演示',
  seeItHeading: (
    <>
      <span className="inline-block">每个命令，</span><wbr />
      <span className="inline-block">一段真实录屏</span>
    </>
  ),
  seeItText: '所有录屏均由 VHS 基于真实 CLI 运行录制，不造假。',
  ctaHeading: (
    <>
      <span className="inline-block">现在就发布你的</span><wbr />
      <span className="inline-block">第一个 Skill</span>
    </>
  ),
  ctaText: '一条命令安装 CLI，五分钟走通完整流程，给你的仓库打上第一个 Skill 版本 Tag。',
  footerQuickstart: '快速开始',
  footerDocs: '文档',
  footerCli: 'CLI 参考',
  footerContributing: '参与贡献',
  footerGitHub: 'GitHub',
  footerHub: 'agore.dev',
  footerEval: 'agore-eval',
};

/** Hairline section label, in the project accent color. */
function Eyebrow({ children }: { children: React.ReactNode }) {
  return (
    <div className="mb-3 flex items-center gap-3 font-mono text-[11px] font-medium uppercase tracking-[0.24em] text-primary">
      <span className="h-1 w-8 bg-primary" />
      {children}
    </div>
  );
}

export function generateStaticParams() {
  return [{ lang: 'en' }, { lang: 'zh' }];
}

export async function generateMetadata(props: { params: Promise<{ lang: string }> }): Promise<Metadata> {
  const { lang } = await props.params;

  return {
    title:
      lang === 'zh'
        ? 'agore-skill | 像发布软件一样发布 Agent Skills'
        : 'agore-skill — Ship Agent Skills like software',
    alternates: {
      canonical: `/${lang}`,
      languages: {
        en: '/en',
        zh: '/zh',
        'x-default': '/en',
      },
    },
  };
}

export default async function HomePage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero: full-bleed brand-night, live-terminal theme */}
      <section>
        <div className="surface-night relative overflow-hidden border-b-2 border-brand-mint bg-[#0a0f17] text-white">
          <div className="surface-grid pointer-events-none absolute inset-0 opacity-10" aria-hidden />
          <div className="relative z-10 mx-auto flex max-w-4xl flex-col items-center gap-6 px-6 pt-20 pb-16 text-center md:pt-24">
            <div className="group inline-flex max-w-full items-center border border-brand-mint bg-brand-mint px-3 py-1.5 font-mono text-[11px] font-semibold text-[#111318] shadow-[4px_4px_0_#8a8ff0] sm:px-4 sm:text-xs">
              <span className="mr-1.5 inline-block size-2 shrink-0 bg-[#111318] sm:mr-2" />
              <span>{t.badge}</span>
              <ChevronRight className="ml-0.5 size-3 shrink-0 transition-transform duration-300 ease-in-out group-hover:translate-x-0.5 motion-reduce:transition-none sm:ml-1" />
            </div>
            <h1 className="text-4xl md:text-6xl">
              {t.heroTitle[0]}
              <br />
              <span className="text-brand-mint">{t.heroTitle[1]}</span>
            </h1>
            <p className="max-w-xl text-balance text-lg text-white/60">
              {t.heroText}
            </p>
            <div className="flex flex-wrap items-center justify-center gap-3">
              <Link
                href={`/${lang}/docs/quickstart`}
                className="inline-flex h-10 items-center rounded-none border border-brand-mint bg-brand-mint px-5 text-sm font-semibold text-[#111318] shadow-[4px_4px_0_#8a8ff0] transition-[transform,box-shadow] motion-reduce:transition-none motion-safe:hover:-translate-y-0.5 motion-safe:hover:shadow-[6px_6px_0_#8a8ff0] motion-safe:active:translate-y-0 motion-safe:active:shadow-[2px_2px_0_#8a8ff0]"
              >
                <BookOpen className="mr-2 size-4" /> {t.readTutorial}
              </Link>
              <Link
                href={`/${lang}/docs`}
                className="inline-flex h-10 items-center rounded-none border border-white/35 bg-[#0a0f17] px-5 text-sm font-medium text-white transition-[background-color,border-color,transform] hover:border-brand-mint hover:bg-white/[0.08] motion-reduce:transition-none motion-safe:hover:-translate-y-0.5 motion-safe:active:translate-y-0"
              >
                {t.browseDocs}
              </Link>
            </div>

            {/* Live terminal: one-shot lint sequence, real rule IDs and output shape */}
            <div className="mt-12 w-full max-w-3xl pb-2 pr-2">
              <AgoreLiveTerminal
                command="agore-skill lint --strict"
                title="skills/demo-skill — zsh"
                accent="#68e0b4"
                accentInk="#0b6b4b"
                accentBright="#b6f5de"
                rows={[
                  { label: 'SPEC-001 frontmatter', state: '✓ pass' },
                  { label: 'LAYOUT-001 layout', state: '✓ pass' },
                  { label: 'CTX-002 L1 budget', state: '✓ 84/400' },
                  { label: 'TRIG-001 trigger', state: '✓ pass' },
                  { label: 'SEC-001 secrets', state: '✓ pass' },
                ]}
                summary="10 rules · 0 errors · 0 warnings"
              />
            </div>
          </div>
        </div>

        {/* Stats row */}
        <div className="border-b border-border bg-background">
          <div className="mx-auto grid max-w-6xl grid-cols-2 md:grid-cols-4">
            {t.stats.map((stat, index) => (
              <div
                key={stat.label}
                className={cn(
                  'px-4 py-7 md:px-6',
                  index % 2 === 1 && 'border-l border-border',
                  index >= 2 && 'border-t border-border md:border-t-0',
                  index >= 2 && 'md:border-l',
                )}
              >
                <div className="flex items-baseline gap-0.5">
                  <span className="font-display text-3xl font-bold tracking-[-0.04em] md:text-[2.1rem]">
                    <NumberTicker value={stat.value} />
                  </span>
                </div>
                <p className="mt-1 text-[12.5px] font-medium text-foreground/80">{stat.label}</p>
                <p className="mt-1 font-mono text-[11px] leading-relaxed text-muted-foreground">{stat.hint}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Design promises: what sets the tool apart */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="mb-8 flex flex-col gap-2">
            <Eyebrow>{t.principlesEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">{t.principlesHeading}</h2>
          </div>
          <div className="grid gap-px border border-foreground/25 bg-border shadow-[6px_6px_0_var(--brand-periwinkle)] md:grid-cols-3">
            {t.principles.map((principle, index) => {
              const Icon = principleIcons[index];
              const headingId = `principle-title-${index}`;
              const linkTextId = `principle-link-${index}`;
              return (
                <div key={principle.title} className="group flex flex-col gap-3 bg-card p-6 transition-colors duration-200 hover:bg-muted/30 motion-reduce:transition-none">
                  <span className="flex size-9 items-center justify-center border border-primary bg-brand-mint-soft text-brand-mint-ink transition-[transform,box-shadow] duration-200 group-hover:-translate-y-0.5 group-hover:shadow-[3px_3px_0_var(--brand-periwinkle)] motion-reduce:transition-none motion-reduce:group-hover:translate-y-0 motion-reduce:group-hover:shadow-none dark:bg-brand-mint dark:text-[#111318]">
                    <Icon className="size-4.5" aria-hidden="true" />
                  </span>
                  <h3 id={headingId} className="font-medium">{principle.title}</h3>
                  <p className="text-sm text-muted-foreground">{principle.text}</p>
                  <Link
                    href={`/${lang}${principle.href}`}
                    aria-labelledby={`${headingId} ${linkTextId}`}
                    className="mt-auto inline-flex items-center gap-1 pt-1 text-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
                  >
                    <span id={linkTextId}>{principle.linkLabel}</span>
                    <ChevronRight className="size-4 transition-transform duration-200 motion-safe:group-hover:translate-x-0.5 motion-reduce:transition-none" aria-hidden="true" />
                  </Link>
                </div>
              );
            })}
          </div>
        </div>
      </section>

      {/* Lifecycle: one animated flow instead of a card grid */}
      <section className="surface-night border-t border-border bg-[#0a0f17] text-foreground">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="mb-4 flex flex-col items-center gap-2 text-center">
            <Eyebrow>{t.lifecycleEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">{t.lifecycleHeading}</h2>
            <p className="max-w-2xl text-muted-foreground">{t.lifecycleText}</p>
          </div>
          <LifecycleFlow lang={lang} />
        </div>
      </section>

      {/* Demo: one tab per command, auto-rotating */}
      <section className="border-t border-border bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="mb-6 flex flex-col items-center gap-2 text-center">
            <Eyebrow>{t.seeItEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">{t.seeItHeading}</h2>
            <p className="max-w-2xl text-muted-foreground">{t.seeItText}</p>
          </div>
          <DemoTabs />
        </div>
      </section>

      {/* Bottom CTA: install command + entry points */}
      <section>
        <div className="surface-night relative overflow-hidden border-y-2 border-brand-mint bg-[#0a0f17] text-white">
          <div className="relative z-10 mx-auto flex max-w-3xl flex-col items-center gap-6 px-6 py-20 text-center">
            <h2 className="text-3xl tracking-tight">{t.ctaHeading}</h2>
            <p className="text-white/60">{t.ctaText}</p>
            <CopyCommand command={installCommand} dark className="w-full max-w-lg" />
            <div className="flex flex-wrap items-center justify-center gap-3">
              <Link
                href={`/${lang}/docs/quickstart`}
                className="inline-flex h-10 items-center rounded-none border border-brand-mint bg-brand-mint px-5 text-sm font-semibold text-[#111318] shadow-[4px_4px_0_#8a8ff0] transition-[transform,box-shadow] motion-reduce:transition-none motion-safe:hover:-translate-y-0.5 motion-safe:hover:shadow-[6px_6px_0_#8a8ff0] motion-safe:active:translate-y-0 motion-safe:active:shadow-[2px_2px_0_#8a8ff0]"
              >
                <BookOpen className="mr-2 size-4" /> {t.readTutorial}
              </Link>
              <Link
                href={`/${lang}/docs`}
                className="inline-flex h-10 items-center rounded-none border border-white/35 bg-[#0a0f17] px-5 text-sm font-medium text-white transition-[background-color,border-color,transform] hover:border-brand-mint hover:bg-white/[0.08] motion-reduce:transition-none motion-safe:hover:-translate-y-0.5 motion-safe:active:translate-y-0"
              >
                {t.browseDocs}
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* Shared registry footer; every colour comes from this site's tokens. */}
      <AgoreFooter
        productName="agore-skill"
        productLabel="SKILL"
        homeHref={`/${lang}`}
        homeLabel={lang === "zh" ? "Agore 首页" : "Agore home"}
        tagline={
          lang === 'zh'
            ? '像发布软件一样发布 Agent Skills'
            : 'Ship Agent Skills like software'
        }
        note="Apache-2.0"
        columns={[
          {
            title: lang === 'zh' ? '文档' : 'Docs',
            links: [
              { label: t.footerQuickstart, href: `/${lang}/docs/quickstart` },
              { label: t.footerDocs, href: `/${lang}/docs` },
              { label: t.footerCli, href: `/${lang}/docs/reference/cli` },
              { label: t.footerContributing, href: `/${lang}/docs/contributing/dev-setup` },
            ],
          },
          {
            title: lang === 'zh' ? '生态' : 'Ecosystem',
            links: [
              {
                label: t.footerGitHub,
                href: 'https://github.com/agore-dev/agore-skill',
                external: true,
              },
              { label: t.footerHub, href: `https://agore.dev/${lang}`, external: true },
              { label: t.footerEval, href: 'https://eval.agore.dev', external: true },
            ],
          },
        ]}
      />
    </main>
  );
}
