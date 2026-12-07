import Link from 'next/link';
import type { Metadata } from 'next';
import {
  BookOpen,
  ChevronRight,
  FlaskConical,
  PackagePlus,
  ScanSearch,
  ShieldCheck,
  Tag,
  Terminal,
  Workflow,
} from 'lucide-react';
import { AnimatedGridPattern } from '@/components/magicui/animated-grid-pattern';
import { BorderBeam } from '@/components/magicui/border-beam';
import { NumberTicker } from '@/components/magicui/number-ticker';
import { AnimatedShinyText } from '@/components/ui/animated-shiny-text';
import { BentoGrid, BentoCard } from '@/components/ui/bento-grid';
import { ShimmerButton } from '@/components/ui/shimmer-button';
import { CopyCommand } from '@/components/copy-command';
import { LiveTerminal } from '@/components/live-terminal';
import { BrandLogo } from '@/components/brand-logo';
import { VhsDemo } from '@/components/vhs-demo';
import { installCommand } from '@/lib/shared';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: [string, string];
  heroText: React.ReactNode;
  readTutorial: string;
  browseDocs: string;
  contributorDocs: string;
  stats: { value: number; label: string; hint: string }[];
  featuresEyebrow: string;
  featuresHeading: string;
  featuresText: string;
  seeItEyebrow: string;
  seeItHeading: string;
  seeItText: string;
  quickstartEyebrow: string;
  quickstartHeading: string;
  quickstartText: string;
  firstSkill: string;
  installation: string;
  commandsEyebrow: string;
  commandsHeading: string;
  commands: [string, string][];
  globalFlags: (lang: string) => React.ReactNode;
  footerUser: string;
  footerContributor: string;
  footerGitHub: string;
  footerHub: string;
  footerEval: string;
};

const features = {
  init: { Icon: Workflow, href: '/docs/user/reference/init', name: 'init' },
  create: { Icon: PackagePlus, href: '/docs/user/reference/create', name: 'create' },
  inspect: { Icon: ScanSearch, href: '/docs/user/reference/inspect', name: 'inspect' },
  lint: { Icon: ShieldCheck, href: '/docs/user/reference/lint', name: 'lint' },
  eval: { Icon: FlaskConical, href: '/docs/user/reference/eval', name: 'eval' },
  release: { Icon: Tag, href: '/docs/user/reference/release', name: 'release' },
} as const;

const snippets: Record<keyof typeof features, string[]> = {
  init: ['$ agore-skill init --yes', '✓ wrote agore.yaml'],
  create: ['$ agore-skill create demo', '✓ Created skills/demo (progressive)'],
  inspect: ['$ agore-skill inspect demo', '✓ L1 84/400 · no orphans · no dead refs'],
  lint: ['$ agore-skill lint --strict', '✓ 10 rules · 0 errors · 0 warnings'],
  eval: ['$ agore-skill eval run tiny-mmlu', '→ agore-eval engine · report ✓'],
  release: ['$ agore-skill release', '✓ demo@v0.1.0 · zip · tar.gz · sha256'],
};

const quickstartEn = [
  {
    title: 'Install',
    code: installCommand,
  },
  {
    title: 'Initialize the repository',
    code: 'agore-skill init --yes',
  },
  {
    title: 'Scaffold your first skill',
    code:
      'agore-skill create demo-skill -t progressive -d "Use when onboarding new contributors to skill authoring."',
  },
  {
    title: 'Lint it',
    code: 'agore-skill lint --strict',
  },
  {
    title: 'Try a local snapshot release',
    code: 'agore-skill release --skill demo-skill --snapshot --clean',
  },
];

const quickstartZh = [
  {
    title: '安装',
    code: installCommand,
  },
  {
    title: '初始化仓库',
    code: 'agore-skill init --yes',
  },
  {
    title: '脚手架第一个 Skill',
    code:
      'agore-skill create demo-skill -t progressive -d "Use when onboarding new contributors to skill authoring."',
  },
  {
    title: '运行 lint',
    code: 'agore-skill lint --strict',
  },
  {
    title: '试一次本地快照发布',
    code: 'agore-skill release --skill demo-skill --snapshot --clean',
  },
];

const en: Copy = {
  badge: 'The production side of Agent Skills',
  heroTitle: ['Ship Agent Skills', 'like software'],
  heroText: (
    <>
      One CLI for the whole skill lifecycle: init, scaffold, inspect, lint,
      and release with independent git tags.{' '}
      <code className="font-mono text-sm">SKILL.md</code> is never rewritten,
      and installers like{' '}
      <code className="font-mono text-sm">npx skills</code> keep working as
      before.
    </>
  ),
  readTutorial: 'Read the tutorial',
  browseDocs: 'Browse the docs',
  contributorDocs: 'Contributor docs',
  stats: [
    { value: 6, label: 'commands', hint: 'one lifecycle' },
    { value: 10, label: 'lint rules', hint: 'deterministic' },
    { value: 3, label: 'templates', hint: 'minimal · progressive · scripted' },
    { value: 2, label: 'bundle formats', hint: 'zip + tar.gz' },
  ],
  featuresEyebrow: 'Lifecycle',
  featuresHeading: 'Six commands, one lifecycle',
  featuresText:
    'Everything between an empty directory and a published release — and nothing else. Each command does one job; SKILL.md is never rewritten.',
  quickstartEyebrow: 'Quickstart',
  quickstartHeading: 'From nothing to a snapshot release in five commands',
  quickstartText:
    'Every template lints clean on the first run. The tutorial walks the same five commands, with real output at each step.',
  seeItEyebrow: 'Demo',
  seeItHeading: 'See it in action',
  seeItText:
    'agore-skill create, recorded live: the interactive form, the scaffold, the generated files. Every demo in the docs is recorded with VHS — never mocked.',
  firstSkill: 'Your first skill end-to-end',
  installation: 'Install and build the CLI',
  commandsEyebrow: 'Reference',
  commandsHeading: 'Command overview',
  commands: [
    ['agore-skill init', 'Create an agore.yaml for this repository'],
    ['agore-skill create [name]', 'Scaffold a new Agent Skill'],
    ['agore-skill inspect [target...]', 'Show the context footprint of one or more skills'],
    ['agore-skill lint [target...]', 'Run deterministic static checks'],
    ['agore-skill eval [args...]', 'Run the separately distributed agore-eval engine'],
    ['agore-skill release', 'Lint, bundle and publish one skill release'],
  ],
  globalFlags: (lang) => (
    <>
      Global flags <code className="font-mono">--config</code> and{' '}
      <code className="font-mono">--verbose</code> work on every command. See the{' '}
      <Link
        href={`/${lang}/docs/user/reference/cli`}
        className="font-medium underline underline-offset-4"
      >
        CLI overview
      </Link>{' '}
      for exit codes and the full flag tables.
    </>
  ),
  footerUser: 'User docs',
  footerContributor: 'Contributor docs',
  footerGitHub: 'GitHub',
  footerHub: 'agore.dev',
  footerEval: 'agore-eval',
};

const featureDescriptions: Record<keyof typeof features, { en: string; zh: string; cta: [string, string] }> = {
  init: {
    en: 'Create a zero-config agore.yaml in seconds. Detected project name, git remote and base branch fill the form for you.',
    zh: '几秒钟生成零配置的 agore.yaml。自动检测的项目名、Git remote 与默认分支会预先填好表单。',
    cta: ['init reference', 'init 参考'],
  },
  create: {
    en: 'Scaffold a skill from three built-in templates — minimal, progressive or scripted — that lint clean on the first run.',
    zh: '从三套内置模板（minimal、progressive、scripted）脚手架新 Skill，首次 lint 即全绿。',
    cta: ['create reference', 'create 参考'],
  },
  inspect: {
    en: 'See the context footprint of every skill: L1/L2/L3 token budgets, referenced files, orphans and dead links.',
    zh: '查看每个 Skill 的上下文占用：L1/L2/L3 token 预算、被引用文件、孤儿文件与死链。',
    cta: ['inspect reference', 'inspect 参考'],
  },
  lint: {
    en: 'Ten deterministic static rules cover frontmatter, layout, budgets, references and secrets. Exit codes made for CI.',
    zh: '十条确定性静态规则覆盖 frontmatter、目录布局、上下文预算、引用与密钥。退出码为 CI 而设计。',
    cta: ['lint reference', 'lint 参考'],
  },
  eval: {
    en: 'A clean passthrough to the separately distributed agore-eval engine, so evaluation stays out of the release path.',
    zh: '对独立分发的 agore-eval 引擎做纯透传，评测不进入发布路径。',
    cta: ['eval reference', 'eval 参考'],
  },
  release: {
    en: 'Independent git tags per skill, reproducible zip and tar.gz bundles, SHA-256 checksums and a path-scoped changelog.',
    zh: '每个 Skill 独立的 Git 标签、可复现的 zip 与 tar.gz 包、SHA-256 校验和与按路径隔离的 changelog。',
    cta: ['release reference', 'release 参考'],
  },
};

const zh: Copy = {
  badge: 'Agent Skills 的生产端工具',
  heroTitle: ['像发布软件一样', '发布 Agent Skills'],
  heroText: (
    <>
      agore-skill 是 Agent Skill 的生产端 CLI：初始化、脚手架、检查上下文占用、
      lint，再到用独立 Git 标签发布。{' '}
      <code className="font-mono text-sm">SKILL.md</code>{' '}
      始终保持原样，<code className="font-mono text-sm">npx skills</code>{' '}
      等消费端工具照常使用。
    </>
  ),
  readTutorial: '阅读教程',
  browseDocs: '浏览文档',
  contributorDocs: '贡献者文档',
  stats: [
    { value: 6, label: '个命令', hint: '一条生命周期' },
    { value: 10, label: '条 lint 规则', hint: '确定性检查' },
    { value: 3, label: '套模板', hint: 'minimal · progressive · scripted' },
    { value: 2, label: '种归档格式', hint: 'zip + tar.gz' },
  ],
  featuresEyebrow: '生命周期',
  featuresHeading: '六个命令，一条生命周期',
  featuresText:
    '覆盖从空目录到正式发布之间的一切，也仅此而已。每个命令只做一件事，SKILL.md 绝不改写。',
  quickstartEyebrow: '快速上手',
  quickstartHeading: '五条命令，从零到快照发布',
  quickstartText:
    '三套模板首次 lint 即全绿。教程逐步演示这五条命令，每步附真实输出。',
  seeItEyebrow: '演示',
  seeItHeading: '实际操作演示',
  seeItText:
    'agore-skill create 的完整操作：交互式表单、脚手架与生成文件。文档中的演示全部由 VHS 真实录制，非摆拍。',
  firstSkill: '端到端完成你的第一个 Skill',
  installation: '安装并构建 CLI',
  commandsEyebrow: '参考',
  commandsHeading: '命令总览',
  commands: [
    ['agore-skill init', '为当前仓库创建 agore.yaml'],
    ['agore-skill create [name]', '脚手架一个新 Agent Skill'],
    ['agore-skill inspect [target...]', '查看一个或多个 Skill 的上下文占用'],
    ['agore-skill lint [target...]', '运行确定性静态检查'],
    ['agore-skill eval [args...]', '运行独立分发的 agore-eval 引擎'],
    ['agore-skill release', '检查、打包并发布一个 Skill 版本'],
  ],
  globalFlags: (lang) => (
    <>
      全局参数 <code className="font-mono">--config</code> 与{' '}
      <code className="font-mono">--verbose</code> 对所有命令生效。退出码与完整参数表见{' '}
      <Link
        href={`/${lang}/docs/user/reference/cli`}
        className="font-medium underline underline-offset-4"
      >
        CLI 总览
      </Link>
      。
    </>
  ),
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

/** Mini CLI snippet rendered at the top of each bento card. */
function TerminalSnippet({ lines }: { lines: string[] }) {
  return (
    <div className="pointer-events-none mx-4 mt-4 rounded-lg border border-white/10 bg-[#0a0f17] p-3 font-mono text-[11px] leading-5 text-white/70">
      {lines.map((line, index) => (
        <p
          key={line}
          className={index === lines.length - 1 ? 'text-brand-mint' : undefined}
        >
          {line}
        </p>
      ))}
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
  const zhIndex = lang === 'zh' ? 1 : 0;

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
              <Link
                href={`/${lang}/docs/contributor`}
                className="inline-flex h-10 items-center rounded-lg border border-white/15 bg-white/[0.03] px-5 text-sm font-medium text-white transition-colors hover:bg-white/[0.08]"
              >
                {t.contributorDocs}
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
        <div className="mx-auto grid max-w-6xl grid-cols-2 border-b border-white/5 md:grid-cols-4">
          {t.stats.map((stat, index) => (
            <div
              key={stat.label}
              className={cn(
                'px-4 py-7 md:px-6',
                index % 2 === 1 && 'border-l border-white/5',
                index >= 2 && 'border-t border-white/5 md:border-t-0',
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

      {/* Feature bento */}
      <section className="border-t border-white/5">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="mb-8 flex flex-col gap-2">
            <Eyebrow>{t.featuresEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">
              {t.featuresHeading}
            </h2>
            <p className="text-muted-foreground">{t.featuresText}</p>
          </div>
          <BentoGrid className="grid-cols-1 md:grid-cols-3 auto-rows-[minmax(0,1fr)] md:auto-rows-[17rem]">
          {Object.entries(features).map(([name, feature]) => {
            const copy = featureDescriptions[name as keyof typeof features];
            return (
              <BentoCard
                key={name}
                name={name}
                Icon={feature.Icon}
                description={zhIndex === 1 ? copy.zh : copy.en}
                href={`/${lang}${feature.href}`}
                cta={copy.cta[zhIndex]}
                background={
                  <TerminalSnippet lines={snippets[name as keyof typeof features]} />
                }
                className={cn('col-span-1 md:col-span-1 relative')}
                >
                  <BorderBeam size={80} duration={9} delay={2} />
                </BentoCard>
              );
            })}
          </BentoGrid>
        </div>
      </section>

      {/* See it in action */}
      <section className="border-t border-white/5">
        <div className="mx-auto w-full max-w-4xl px-6 py-16">
          <div className="mb-6 flex flex-col items-center gap-2 text-center">
            <Eyebrow>{t.seeItEyebrow}</Eyebrow>
            <h2 className="text-3xl tracking-tight">{t.seeItHeading}</h2>
            <p className="max-w-2xl text-muted-foreground">{t.seeItText}</p>
          </div>
          <VhsDemo
          name="create"
          format="mp4"
          alt="Terminal recording of agore-skill create: the huh form opens with Skill Name, What does this skill do?, When should the agent trigger this skill? and a Template select. The operator types demo-skill, a description and a trigger, nudges the template highlight and submits; the CLI answers with a green Created skills/demo-skill (progressive) line and the scaffolded file list."
        />
          <p className="mt-2 text-sm text-muted-foreground">
            <Link
              href={`/${lang}/docs/user/tutorials/first-skill`}
              className="inline-flex items-center gap-1 font-medium text-primary underline-offset-4 hover:underline"
            >
              {t.firstSkill} <ChevronRight className="size-4" />
            </Link>
          </p>
        </div>
      </section>

      {/* Quickstart */}
      <section className="border-t border-white/5">
        <div className="mx-auto w-full max-w-6xl px-6 py-16">
          <div className="grid gap-10 lg:grid-cols-2">
            <div className="flex flex-col gap-4">
              <Eyebrow>{t.quickstartEyebrow}</Eyebrow>
              <h2 className="text-3xl tracking-tight">
                {t.quickstartHeading}
              </h2>
              <p className="text-muted-foreground">{t.quickstartText}</p>
              <div className="flex flex-col gap-2">
                <Link
                  href={`/${lang}/docs/user/tutorials/first-skill`}
                  className="inline-flex items-center gap-1 text-sm font-medium text-primary underline-offset-4 hover:underline"
                >
                  {t.firstSkill} <ChevronRight className="size-4" />
                </Link>
                <Link
                  href={`/${lang}/docs/user/tutorials/installation`}
                  className="inline-flex items-center gap-1 text-sm font-medium text-primary underline-offset-4 hover:underline"
                >
                  {t.installation} <ChevronRight className="size-4" />
                </Link>
              </div>
            </div>
            <ol className="flex flex-col gap-3">
              {(lang === 'zh' ? quickstartZh : quickstartEn).map((step, index) => (
                <li
                  key={step.title}
                  className="relative flex flex-col gap-2 rounded-xl border border-white/8 bg-card p-4"
                >
                  <div className="flex items-center gap-3">
                    <span className="flex size-6 items-center justify-center rounded-full bg-secondary font-mono text-xs text-muted-foreground">
                      {index + 1}
                    </span>
                    <span className="text-sm font-medium">{step.title}</span>
                  </div>
                  <code className="overflow-x-auto rounded-md bg-muted/60 px-3 py-2 font-mono text-xs text-foreground/90">
                    {step.code}
                  </code>
                </li>
              ))}
            </ol>
          </div>
        </div>
      </section>

      {/* Command overview */}
      <section className="border-t border-white/5">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 pb-24">
          <div className="mb-6 flex flex-col gap-2">
            <Eyebrow>{t.commandsEyebrow}</Eyebrow>
            <div className="flex items-center gap-3">
              <Terminal className="size-5 text-muted-foreground" />
              <h2 className="text-3xl tracking-tight">
                {t.commandsHeading}
              </h2>
            </div>
          </div>
          <div className="overflow-hidden rounded-xl border border-white/8 bg-card">
            {t.commands.map(([command, description], index) => (
              <Link
                key={command}
                href={`/${lang}/docs/user/reference/cli`}
                className={cn(
                  'flex flex-col gap-1 px-5 py-3.5 text-sm transition-colors hover:bg-accent md:flex-row md:items-center md:justify-between',
                  index > 0 && 'border-t border-white/6',
                )}
              >
                <code className="font-mono text-foreground">{command}</code>
                <span className="text-muted-foreground md:text-right">
                  {description}
                </span>
              </Link>
            ))}
          </div>
          <p className="mt-4 text-sm text-muted-foreground">{t.globalFlags(lang)}</p>
        </div>
      </section>

      {/* Unified simple footer */}
      <footer className="border-t border-white/5 py-8">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-6 text-sm text-muted-foreground md:flex-row md:items-center md:justify-between">
          <div className="flex items-center gap-2.5">
            <BrandLogo />
            <span className="text-xs">Apache-2.0</span>
          </div>
          <nav className="flex flex-wrap items-center gap-5">
            <Link href={`/${lang}/docs/user`} className="hover:text-foreground">
              {t.footerUser}
            </Link>
            <Link href={`/${lang}/docs/contributor`} className="hover:text-foreground">
              {t.footerContributor}
            </Link>
            <a
              href="https://github.com/agore-dev/agore-skill"
              target="_blank"
              rel="noreferrer"
              className="hover:text-foreground"
            >
              {t.footerGitHub}
            </a>
            <a
              href="https://agore.dev"
              target="_blank"
              rel="noreferrer"
              className="hover:text-foreground"
            >
              {t.footerHub}
            </a>
            <a
              href="https://eval.agore.dev"
              target="_blank"
              rel="noreferrer"
              className="hover:text-foreground"
            >
              {t.footerEval}
            </a>
          </nav>
        </div>
      </footer>
    </main>
  );
}
