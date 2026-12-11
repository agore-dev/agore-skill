import Link from 'next/link';
import type { Metadata } from 'next';
import {
  BookOpen,
  ChevronRight,
  FileCheck,
  Gauge,
  Unplug,
} from 'lucide-react';
import { AnimatedGridPattern } from '@/components/magicui/animated-grid-pattern';
import { NumberTicker } from '@/components/magicui/number-ticker';
import { AnimatedShinyText } from '@/components/ui/animated-shiny-text';
import { ShimmerButton } from '@/components/ui/shimmer-button';
import { CopyCommand } from '@/components/copy-command';
import { LiveTerminal } from '@/components/live-terminal';
import { LifecycleFlow } from '@/components/lifecycle-flow';
import { DemoTabs } from '@/components/demo-tabs';
import { AgoreFooter } from '@/components/agore-footer';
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
  principlesHeading: string;
  principles: { title: string; text: string; href: string; linkLabel: string }[];
  lifecycleEyebrow: string;
  lifecycleHeading: string;
  lifecycleText: string;
  seeItEyebrow: string;
  seeItHeading: string;
  seeItText: string;
  ctaHeading: string;
  ctaText: string;
  footerUser: string;
  footerContributor: string;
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
  readTutorial: 'Read the tutorial',
  browseDocs: 'Browse the docs',
  stats: [
    { value: 6, label: 'commands', hint: 'one lifecycle' },
    { value: 10, label: 'lint rules', hint: 'deterministic' },
    { value: 3, label: 'templates', hint: 'minimal · progressive · scripted' },
    { value: 2, label: 'bundle formats', hint: 'zip + tar.gz' },
  ],
  principlesEyebrow: 'Design promises',
  principlesHeading: 'Three rules it keeps',
  principles: [
    {
      title: 'Your source, your tags',
      text: 'Versions live in git tags only. A release reads SKILL.md and never touches it.',
      href: '/docs/user/explanation/git-tag-ssot',
      linkLabel: 'Why',
    },
    {
      title: 'What passes locally passes in CI',
      text: 'Lint and bundling never touch the network. Same input, same output, on any machine.',
      href: '/docs/contributor/explanation/deterministic-offline-design',
      linkLabel: 'Why',
    },
    {
      title: 'Installers never notice it',
      text: 'The artifact is a standard skill bundle. npx skills and friends install it with zero adaptation.',
      href: '/docs/user/explanation/production-consumption-boundary',
      linkLabel: 'Why',
    },
  ],
  lifecycleEyebrow: 'Lifecycle',
  lifecycleHeading: 'From an empty directory to a release, one pipeline',
  lifecycleText: 'Five commands, each doing one job, end to end.',
  seeItEyebrow: 'Demo',
  seeItHeading: 'One real recording per command',
  seeItText:
    'Every recording is rendered by VHS from a tape script, never mocked.',
  ctaHeading: 'Ready to ship your first skill?',
  ctaText: 'One command to install, five minutes to your first release.',
  footerUser: 'User docs',
  footerContributor: 'Contributor docs',
  footerGitHub: 'GitHub',
  footerHub: 'agore.dev',
  footerEval: 'agore-eval',
};

const zh: Copy = {
  badge: 'Agent Skills 的生产端工具',
  heroTitle: ['像发布软件一样', '发布 Agent Skills'],
  heroText: '一个 CLI 覆盖 Skill 开发的完整生命周期，为开发者体验而精心设计。',
  readTutorial: '阅读教程',
  browseDocs: '浏览文档',
  stats: [
    { value: 6, label: '个命令', hint: '一条生命周期' },
    { value: 10, label: '条 lint 规则', hint: '全部确定性' },
    { value: 3, label: '套模板', hint: 'minimal · progressive · scripted' },
    { value: 2, label: '种归档格式', hint: 'zip + tar.gz' },
  ],
  principlesEyebrow: '设计承诺',
  principlesHeading: '三条规矩',
  principles: [
    {
      title: '源文件归你，版本归 Tag',
      text: '发布只读 SKILL.md，版本号只存在于 Git Tag，源码树发布前后一字不差。',
      href: '/docs/user/explanation/git-tag-ssot',
      linkLabel: '为什么',
    },
    {
      title: '本地过什么，CI 就过什么',
      text: 'lint 与打包全程不访问网络，相同输入在任何机器上得到相同输出。',
      href: '/docs/contributor/explanation/deterministic-offline-design',
      linkLabel: '为什么',
    },
    {
      title: '装的人不必知道你用过它',
      text: '产物是标准 Skill 归档，npx skills 等安装器零适配直接使用。',
      href: '/docs/user/explanation/production-consumption-boundary',
      linkLabel: '为什么',
    },
  ],
  lifecycleEyebrow: '生命周期',
  lifecycleHeading: '从空目录到发布，一条流水线',
  lifecycleText: '五个命令各管一段，首尾相接。',
  seeItEyebrow: '演示',
  seeItHeading: '每个命令，一段真实录屏',
  seeItText: '所有录屏由 VHS 从磁带脚本真实录制，可复现。',
  ctaHeading: '准备好发布你的第一个 Skill 了？',
  ctaText: '一条命令安装，五分钟走完教程。',
  footerUser: '用户文档',
  footerContributor: '贡献者文档',
  footerGitHub: 'GitHub',
  footerHub: 'agore.dev',
  footerEval: 'agore-eval',
};

/** Hairline section label, in the project accent color. */
function Eyebrow({ children }: { children: React.ReactNode }) {
  return (
    <div className="mb-3 flex items-center gap-3 text-[11px] font-medium uppercase tracking-[0.3em] text-primary/80">
      <span className="h-px w-8 bg-primary/40" />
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
        ? 'agore-skill — 像发布软件一样发布 Agent Skills'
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
        <div className="relative overflow-hidden border-b border-white/8 bg-[#0a0f17] text-white">
          <AnimatedGridPattern
            className="text-white/[0.07]"
            maxOpacity={0.18}
            numSquares={40}
            width={52}
            height={52}
            duration={6}
          />
          <div className="pointer-events-none absolute -top-48 left-1/2 h-[420px] w-[760px] -translate-x-1/2 rounded-full bg-[radial-gradient(closest-side,rgba(104,224,180,0.22),rgba(104,224,180,0.04),transparent)]" />
          <div className="pointer-events-none absolute -right-40 top-1/3 size-[420px] rounded-full bg-[radial-gradient(closest-side,rgba(138,143,240,0.14),transparent)]" />
          {/* Giant wordmark, anchored left */}
          <div
            aria-hidden
            className="pointer-events-none absolute top-1/2 -left-10 hidden -translate-y-1/2 font-display text-[13rem] leading-none font-bold tracking-tighter text-brand-mint/[0.05] select-none md:block"
          >
            SKILL
          </div>

          <div className="relative z-10 mx-auto flex max-w-3xl flex-col items-center gap-6 px-6 pt-20 pb-14 text-center md:pt-24">
            <div className="group rounded-full border border-white/12 bg-white/[0.045] px-4 py-1.5 text-sm text-white/70 backdrop-blur">
              <AnimatedShinyText className="inline-flex items-center justify-center">
                <span className="mr-1.5 inline-block size-2 rounded-full bg-brand-mint" />
                <span>{t.badge}</span>
                <ChevronRight className="ml-1 size-3 transition-transform duration-300 ease-in-out group-hover:translate-x-0.5" />
              </AnimatedShinyText>
            </div>
            <h1 className="text-4xl md:text-6xl">
              {t.heroTitle[0]}
              <br />
              <span className="gradient-text">{t.heroTitle[1]}</span>
            </h1>
            <p className="max-w-xl text-balance text-lg text-white/60">
              {t.heroText}
            </p>
            <div className="flex flex-wrap items-center justify-center gap-3">
              <Link href={`/${lang}/docs/user/tutorials`}>
                <ShimmerButton
                  background="linear-gradient(135deg, #0b6b4b, #12a06c)"
                  shimmerColor="#b6f5de"
                  borderRadius="0.625rem"
                  className="h-10 text-sm text-white"
                >
                  <BookOpen className="mr-2 size-4" /> {t.readTutorial}
                </ShimmerButton>
              </Link>
              <Link
                href={`/${lang}/docs`}
                className="inline-flex h-10 items-center rounded-lg border border-white/15 bg-white/[0.03] px-5 text-sm font-medium text-white transition-colors hover:bg-white/[0.08]"
              >
                {t.browseDocs}
              </Link>
            </div>

            {/* Live terminal: lint loop, real rule IDs and real output shape */}
            <div className="mt-12 w-full max-w-2xl">
              <LiveTerminal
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
        <div className="mx-auto grid max-w-6xl grid-cols-2 border-b md:grid-cols-4">
          {t.stats.map((stat, index) => (
            <div
              key={stat.label}
              className={cn(
                'px-4 py-7 md:px-6',
                index % 2 === 1 && 'border-l',
                index >= 2 && 'border-t md:border-t-0',
                index >= 2 && 'md:border-l',
              )}
            >
              <div className="flex items-baseline gap-0.5">
                <span className="font-display text-3xl font-bold tracking-[-0.04em] md:text-[2.1rem]">
                  <NumberTicker value={stat.value} />
                </span>
              </div>
              <p className="mt-1 text-[12.5px] font-medium text-foreground/80">{stat.label}</p>
              <p className="mt-0.5 font-mono text-[10px] text-muted-foreground/70">{stat.hint}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Design promises: what sets the tool apart */}
      <section className="border-t">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="mb-8 flex flex-col gap-2">
            <Eyebrow>{t.principlesEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">{t.principlesHeading}</h2>
          </div>
          <div className="grid gap-px overflow-hidden rounded-xl border bg-border md:grid-cols-3">
            {t.principles.map((principle, index) => {
              const Icon = principleIcons[index];
              return (
                <div key={principle.title} className="flex flex-col gap-3 bg-card p-6">
                  <Icon className="size-5 text-primary" />
                  <h3 className="font-medium">{principle.title}</h3>
                  <p className="text-sm text-muted-foreground">{principle.text}</p>
                  <Link
                    href={`/${lang}${principle.href}`}
                    className="mt-auto inline-flex items-center gap-1 pt-1 text-sm font-medium text-primary underline-offset-4 hover:underline"
                  >
                    {principle.linkLabel} <ChevronRight className="size-4" />
                  </Link>
                </div>
              );
            })}
          </div>
        </div>
      </section>

      {/* Lifecycle: one animated flow instead of a card grid */}
      <section className="border-t">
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
      <section className="border-t">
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
      <section className="border-t">
        <div className="relative overflow-hidden bg-[#0a0f17] text-white">
          <div className="pointer-events-none absolute -top-32 left-1/2 h-[300px] w-[560px] -translate-x-1/2 rounded-full bg-[radial-gradient(closest-side,rgba(104,224,180,0.18),transparent)]" />
          <div className="relative z-10 mx-auto flex max-w-2xl flex-col items-center gap-6 px-6 py-20 text-center">
            <h2 className="text-3xl tracking-tight">{t.ctaHeading}</h2>
            <p className="text-white/60">{t.ctaText}</p>
            <CopyCommand command={installCommand} dark className="w-full max-w-lg" />
            <div className="flex flex-wrap items-center justify-center gap-3">
              <Link href={`/${lang}/docs/user/tutorials`}>
                <ShimmerButton
                  background="linear-gradient(135deg, #0b6b4b, #12a06c)"
                  shimmerColor="#b6f5de"
                  borderRadius="0.625rem"
                  className="h-10 text-sm text-white"
                >
                  <BookOpen className="mr-2 size-4" /> {t.readTutorial}
                </ShimmerButton>
              </Link>
              <Link
                href={`/${lang}/docs`}
                className="inline-flex h-10 items-center rounded-lg border border-white/15 bg-white/[0.03] px-5 text-sm font-medium text-white transition-colors hover:bg-white/[0.08]"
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
              { label: t.footerUser, href: `/${lang}/docs/user` },
              { label: t.footerContributor, href: `/${lang}/docs/contributor` },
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
              { label: t.footerHub, href: 'https://agore.dev', external: true },
              { label: t.footerEval, href: 'https://eval.agore.dev', external: true },
            ],
          },
        ]}
      />
    </main>
  );
}
