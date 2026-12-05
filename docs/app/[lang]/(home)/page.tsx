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
import { AnimatedShinyText } from '@/components/ui/animated-shiny-text';
import { BorderBeam } from '@/components/ui/border-beam';
import { BentoGrid, BentoCard } from '@/components/ui/bento-grid';
import { DotPattern } from '@/components/ui/dot-pattern';
import { ShimmerButton } from '@/components/ui/shimmer-button';
import { CopyCommand } from '@/components/copy-command';
import { VhsDemo } from '@/components/vhs-demo';
import { Badge } from '@/components/ui/badge';
import { installCommand } from '@/lib/shared';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: [string, string];
  heroText: React.ReactNode;
  readTutorial: string;
  browseDocs: string;
  contributorDocs: string;
  featuresHeading: string;
  featuresText: string;
  seeItHeading: string;
  seeItText: string;
  quickstartHeading: string;
  quickstartText: string;
  firstSkill: string;
  installation: string;
  commandsHeading: string;
  commands: [string, string][];
  globalFlags: (lang: string) => React.ReactNode;
  footerTagline: string;
  footerDocs: string;
  footerUser: string;
  footerContributor: string;
  footerGitHub: string;
  footerSkillsSh: string;
};

const features = {
  init: { Icon: Workflow, href: '/docs/user/reference/init', name: 'init' },
  create: { Icon: PackagePlus, href: '/docs/user/reference/create', name: 'create' },
  inspect: { Icon: ScanSearch, href: '/docs/user/reference/inspect', name: 'inspect' },
  lint: { Icon: ShieldCheck, href: '/docs/user/reference/lint', name: 'lint' },
  eval: { Icon: FlaskConical, href: '/docs/user/reference/eval', name: 'eval' },
  release: { Icon: Tag, href: '/docs/user/reference/release', name: 'release' },
} as const;

const quickstart = [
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

const en: Copy = {
  badge: 'The production side of Agent Skills',
  heroTitle: ['Ship Agent Skills', 'like software'],
  heroText: (
    <>
      agore-skill manages the authoring side of Agent Skills: initialize,
      scaffold, inspect context budgets, lint, and release with independent git
      tags — while <code className="font-mono text-sm">SKILL.md</code> stays
      untouched and consumption tools like{' '}
      <code className="font-mono text-sm">npx skills</code> stay orthogonal.
    </>
  ),
  readTutorial: 'Read the tutorial',
  browseDocs: 'Browse the docs',
  contributorDocs: 'Contributor docs',
  featuresHeading: 'Six commands, one lifecycle',
  featuresText:
    'Everything a skill needs between an empty directory and a published release. No overlapping tools, no mode fields, no SKILL.md rewrites.',
  quickstartHeading: 'From nothing to a snapshot release in five commands',
  quickstartText:
    'Every generated template lints clean with zero errors and zero warnings, so the happy path never blocks. The tutorial walks the same five commands with the real expected output at each step.',
  seeItHeading: 'See it in action',
  seeItText:
    'A real recording of agore-skill create — the interactive form, the scaffold, the generated files. Every demo in the docs is rendered by VHS from the actual CLI.',
  firstSkill: 'Your first skill end-to-end',
  installation: 'Install and build the CLI',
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
  footerTagline: ' — the skill production-side CLI of the Agore ecosystem.',
  footerDocs: 'Docs',
  footerUser: 'User docs',
  footerContributor: 'Contributor docs',
  footerGitHub: 'GitHub',
  footerSkillsSh: 'skills.sh',
};

const featureDescriptions: Record<keyof typeof features, { en: string; zh: string; cta: [string, string] }> = {
  init: {
    en: 'Create a zero-config agore.yaml in seconds. Detected project name, git remote and base branch fill the form for you.',
    zh: '几秒钟生成零配置的 agore.yaml。自动检测的项目名、Git remote 与默认分支会预先填好表单。',
    cta: ['init reference', 'init 参考'],
  },
  create: {
    en: 'Scaffold a skill from three built-in templates — minimal, progressive or scripted — that lint clean on the first run.',
    zh: '从三套内置模板（minimal、progressive、scripted）脚手架新技能，首次 lint 即全绿。',
    cta: ['create reference', 'create 参考'],
  },
  inspect: {
    en: 'See the context footprint of every skill: L1/L2/L3 token budgets, referenced files, orphans and dead links.',
    zh: '查看每个技能的上下文占用：L1/L2/L3 token 预算、被引用文件、孤儿文件与死链。',
    cta: ['inspect reference', 'inspect 参考'],
  },
  lint: {
    en: 'Ten deterministic static rules cover frontmatter, layout, budgets, references and secrets. Exit codes made for CI.',
    zh: '十条确定性静态规则覆盖 frontmatter、目录布局、上下文预算、引用与密钥。退出码为 CI 而设计。',
    cta: ['lint reference', 'lint 参考'],
  },
  eval: {
    en: 'A clean passthrough to the separately distributed agore-eval engine, so evaluation stays out of the release path.',
    zh: '对独立分发的 agore-eval 引擎做纯透传，评测与发布路径保持正交。',
    cta: ['eval reference', 'eval 参考'],
  },
  release: {
    en: 'Independent git tags per skill, reproducible zip and tar.gz bundles, SHA-256 checksums and a path-scoped changelog.',
    zh: '每个技能独立的 Git 标签、可复现的 zip 与 tar.gz 包、SHA-256 校验和与按路径隔离的 changelog。',
    cta: ['release reference', 'release 参考'],
  },
};

const zh: Copy = {
  badge: 'Agent Skills 的生产端工具',
  heroTitle: ['像发布软件一样', '发布 Agent Skills'],
  heroText: (
    <>
      agore-skill 管理 Agent Skills 的创作端：初始化、脚手架、透视上下文预算、
      静态检查，并用独立 Git 标签发布——{' '}
      <code className="font-mono text-sm">SKILL.md</code>{' '}
      始终保持原样，与 <code className="font-mono text-sm">npx skills</code>{' '}
      等消费端工具严格正交。
    </>
  ),
  readTutorial: '阅读教程',
  browseDocs: '浏览文档',
  contributorDocs: '贡献者文档',
  featuresHeading: '六个命令，一条生命周期',
  featuresText:
    '覆盖从空目录到已发布版本之间的一切。没有功能重叠的工具，没有 mode 字段，绝不改写 SKILL.md。',
  quickstartHeading: '五条命令，从零到快照发布',
  quickstartText:
    '所有生成的模板首次 lint 即零错误零警告，顺利路径永不阻塞。教程将带你逐步走完这五条命令，每一步都有真实输出。',
  seeItHeading: '实际操作演示',
  seeItText:
    '`agore-skill create` 的真实录屏——交互式表单、脚手架与生成文件。文档中的每个演示均由 VHS 对真实 CLI 录制。',
  firstSkill: '端到端完成你的第一个技能',
  installation: '安装并构建 CLI',
  commandsHeading: '命令总览',
  commands: [
    ['agore-skill init', '为当前仓库创建 agore.yaml'],
    ['agore-skill create [name]', '脚手架一个新 Agent Skill'],
    ['agore-skill inspect [target...]', '查看一个或多个技能的上下文占用'],
    ['agore-skill lint [target...]', '运行确定性静态检查'],
    ['agore-skill eval [args...]', '运行独立分发的 agore-eval 引擎'],
    ['agore-skill release', '检查、打包并发布一次技能版本'],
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
  footerTagline: ' —— Agore 生态中技能生产端 CLI。',
  footerDocs: '文档',
  footerUser: '用户文档',
  footerContributor: '贡献者文档',
  footerGitHub: 'GitHub',
  footerSkillsSh: 'skills.sh',
};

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
      {/* Hero */}
      <section className="relative overflow-hidden px-6 pt-24 pb-16 text-center md:pt-32">
        <DotPattern
          className={cn(
            '[mask-image:radial-gradient(360px_circle_at_center,white,transparent)]',
          )}
        />
        <div className="relative z-10 mx-auto flex max-w-3xl flex-col items-center gap-6">
          <div className="group rounded-full border border-black/5 bg-background px-4 py-1.5 text-sm shadow-[inset_10px_-50px_20px_0px_rgba(0,0,0,.05)] backdrop-blur transition-shadow hover:shadow-[inset_10px_-50px_20px_0px_rgba(0,0,0,.1)] dark:border-white/5">
            <AnimatedShinyText className="inline-flex items-center justify-center">
              <span className="mr-1.5 inline-block size-2 rounded-full bg-emerald-500" />
              <span>{t.badge}</span>
              <ChevronRight className="ml-1 size-3 transition-transform duration-300 ease-in-out group-hover:translate-x-0.5" />
            </AnimatedShinyText>
          </div>
          <h1 className="text-4xl font-semibold tracking-tight md:text-6xl">
            {t.heroTitle[0]}
            <br />
            {t.heroTitle[1]}
          </h1>
          <p className="max-w-xl text-balance text-lg text-muted-foreground">
            {t.heroText}
          </p>
          <CopyCommand command={installCommand} className="w-full max-w-lg" />
          <div className="flex flex-wrap items-center justify-center gap-3">
            <Link href={`/${lang}/docs/user/tutorials`}>
              <ShimmerButton
                background="transparent"
                borderRadius="0.625rem"
                className="h-10 text-sm text-foreground dark:text-foreground [--shimmer-color:var(--muted-foreground)]"
              >
                <BookOpen className="mr-2 size-4" /> {t.readTutorial}
              </ShimmerButton>
            </Link>
            <Link
              href={`/${lang}/docs`}
              className="inline-flex h-10 items-center rounded-lg border px-5 text-sm font-medium transition-colors hover:bg-accent"
            >
              {t.browseDocs}
            </Link>
            <Link
              href={`/${lang}/docs/contributor`}
              className="inline-flex h-10 items-center rounded-lg border px-5 text-sm font-medium transition-colors hover:bg-accent"
            >
              {t.contributorDocs}
            </Link>
          </div>
        </div>
      </section>

      {/* Feature bento */}
      <section className="mx-auto w-full max-w-6xl px-6 py-12">
        <div className="mb-8 flex flex-col gap-2">
          <h2 className="text-2xl font-semibold tracking-tight">
            {t.featuresHeading}
          </h2>
          <p className="text-muted-foreground">{t.featuresText}</p>
        </div>
        <BentoGrid className="grid-cols-1 md:grid-cols-3 auto-rows-[minmax(0,1fr)] md:auto-rows-[16rem]">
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
                  <div className="absolute flex size-full flex-col items-start gap-2 p-4">
                    <Badge variant="outline" className="font-mono">
                      {name}
                    </Badge>
                    <div className="flex-1" />
                    <div className="h-16 w-full rounded-md bg-gradient-to-br from-muted/60 to-transparent" />
                  </div>
                }
                className={cn('col-span-1 md:col-span-1 relative')}
              >
                <BorderBeam size={80} duration={9} delay={2} />
              </BentoCard>
            );
          })}
        </BentoGrid>
      </section>

      {/* See it in action */}
      <section className="mx-auto w-full max-w-4xl px-6 py-12">
        <div className="mb-6 flex flex-col items-center gap-2 text-center">
          <h2 className="text-2xl font-semibold tracking-tight">{t.seeItHeading}</h2>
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
      </section>

      {/* Quickstart */}
      <section className="mx-auto w-full max-w-6xl px-6 py-12">
        <div className="grid gap-10 lg:grid-cols-2">
          <div className="flex flex-col gap-4">
            <h2 className="text-2xl font-semibold tracking-tight">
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
            {quickstart.map((step, index) => (
              <li
                key={step.title}
                className="relative flex flex-col gap-2 rounded-xl border bg-background p-4 shadow-sm"
              >
                <div className="flex items-center gap-3">
                  <span className="flex size-6 items-center justify-center rounded-full bg-muted font-mono text-xs text-muted-foreground">
                    {index + 1}
                  </span>
                  <span className="text-sm font-medium">{step.title}</span>
                </div>
                <code className="overflow-x-auto rounded-md bg-muted/50 px-3 py-2 font-mono text-xs text-foreground/90">
                  {step.code}
                </code>
              </li>
            ))}
          </ol>
        </div>
      </section>

      {/* Command overview */}
      <section className="mx-auto w-full max-w-6xl px-6 py-12 pb-20">
        <div className="mb-6 flex items-center gap-3">
          <Terminal className="size-5 text-muted-foreground" />
          <h2 className="text-2xl font-semibold tracking-tight">
            {t.commandsHeading}
          </h2>
        </div>
        <div className="overflow-hidden rounded-xl border bg-background shadow-sm">
          {t.commands.map(([command, description], index) => (
            <Link
              key={command}
              href={`/${lang}/docs/user/reference/cli`}
              className={cn(
                'flex flex-col gap-1 px-5 py-3.5 text-sm transition-colors hover:bg-accent md:flex-row md:items-center md:justify-between',
                index > 0 && 'border-t',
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
      </section>

      {/* Footer */}
      <footer className="border-t py-10">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-6 text-sm text-muted-foreground md:flex-row md:items-center md:justify-between">
          <div>
            <span className="font-semibold text-foreground">agore-skill</span>
            {t.footerTagline}
          </div>
          <div className="flex flex-wrap items-center gap-5">
            <Link href={`/${lang}/docs`} className="hover:text-foreground">
              {t.footerDocs}
            </Link>
            <Link
              href={`/${lang}/docs/user`}
              className="hover:text-foreground"
            >
              {t.footerUser}
            </Link>
            <Link
              href={`/${lang}/docs/contributor`}
              className="hover:text-foreground"
            >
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
              href="https://skills.sh"
              target="_blank"
              rel="noreferrer"
              className="hover:text-foreground"
            >
              {t.footerSkillsSh}
            </a>
          </div>
        </div>
      </footer>
    </main>
  );
}
