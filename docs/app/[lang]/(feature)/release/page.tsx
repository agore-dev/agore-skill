import Link from 'next/link';
import type { Metadata } from 'next';
import {
  ArrowRight,
  FileArchive,
  GitBranch,
  PackageCheck,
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
  invariantsEyebrow: string;
  invariantsHeading: React.ReactNode;
  invariants: { no: string; title: string; text: string }[];
  modesEyebrow: string;
  modesHeading: React.ReactNode;
  modes: { name: string; tag: string; points: string[]; tone: 'snapshot' | 'real' }[];
  modesNote: string;
  pipelineEyebrow: string;
  pipelineHeading: React.ReactNode;
  steps: { title: string; text: string; command?: string }[];
  artifactsHeading: string;
  artifacts: { file: string; desc: string }[];
  publishersCaption: string;
  guardrailsEyebrow: string;
  guardrailsHeading: React.ReactNode;
  guardrails: { error: string; text: string }[];
  nextEyebrow: string;
  nextTitle: string;
  nextSteps: { title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'Release · 可复现发布',
  heroTitle: (
    <>
      不改一行正文，靠 Git Tag
      <br />
      实现<span className="text-brand-mint-ink dark:text-brand-mint">可复现发布</span>。
    </>
  ),
  heroText:
    '本地快照零配置演练，独立 Git Tag 正式打包，一次构建生成确定性归档、校验和与多上游发布产物。',
  invariantsEyebrow: '01 · 两条核心不变式',
  invariantsHeading: '发布再频繁，也绝不越过这两条线',
  invariants: [
    {
      no: '01',
      title: '零正文侵入',
      text: '版本只存在于独立 Git Tag（<skill>/vX.Y.Z），release 绝不改写 SKILL.md，也不产生冗余版本 Commit。lint --fix 只负责原子修复安全的 frontmatter 与脚本权限问题。',
    },
    {
      no: '02',
      title: '离线确定性',
      text: '同一份源码在任何机器产出字节级一致的归档与校验和：固定归档时间戳、确定性排序、共享文件过滤管道。正式发布前强制通过 Lint 门禁。',
    },
  ],
  modesEyebrow: '02 · 先分清两种模式',
  modesHeading: '快照演练与正式发布，一张表讲清',
  modes: [
    {
      name: '本地快照',
      tag: '--snapshot',
      tone: 'snapshot',
      points: [
        '零配置运行，无需 agore.yaml',
        '无需 Tag，也不要求工作区干净',
        '固定版本 v0.0.0-snapshot',
        '从不上传任何远端',
      ],
    },
    {
      name: '正式发布',
      tag: '<skill>/vX.Y.Z',
      tone: 'real',
      points: [
        'HEAD 需存在精确版本 Tag（或 --tag 指定）',
        '工作区必须干净',
        '需配置 agore.yaml',
        '按 publishers 发布至 GitHub Releases / ClawHub',
      ],
    },
  ],
  modesNote: '建议每次正式打 Tag 前，先用快照模式完整演练一次打包与校验。',
  pipelineEyebrow: '03 · 四步发布流水线',
  pipelineHeading: '从本地演练到多上游分发',
  steps: [
    { title: '本地快照演练', text: '零配置打包到 dist/，校验归档结构与校验和。', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
    { title: '打独立 Tag', text: '为目标 Skill 打上精确版本 Tag 并推送，如 demo-skill/v1.2.0。', command: 'git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0' },
    { title: 'Lint 门禁与确定性打包', text: 'release 先跑 Lint 门禁（Error 即中止），再生成四个确定性产物。', command: 'agore-skill release' },
    { title: '分发至 GitHub Releases / ClawHub', text: '按 agore.yaml 的 publishers 顺序上传；快照模式永远不上传。' },
  ],
  artifactsHeading: '一次构建，四个产物',
  artifacts: [
    { file: '<skill>_<version>.zip', desc: '顶层目录为 <skill>/ 的 Zip 归档' },
    { file: '<skill>_<version>.tar.gz', desc: '结构相同的 Gzipped Tar 归档' },
    { file: '<skill>_<version>_checksums.txt', desc: '两个归档的 SHA-256 校验和，兼容 sha256sum -c' },
    { file: '<skill>_<version>_CHANGELOG.md', desc: '消费端安装命令与限定在该 Skill 目录下的提交列表' },
  ],
  publishersCaption: 'agore.yaml · skill.release.publishers',
  guardrailsEyebrow: '04 · 安全中止护栏',
  guardrailsHeading: 'CLI 先替你踩下刹车',
  guardrails: [
    { error: 'Working tree is not clean; commit or stash changes before releasing x', text: '正式发布要求工作区干净，先把改动 commit 或 stash，保证 Tag 严格对应一份提交快照。' },
    { error: 'No exact tag on HEAD (use --tag or --snapshot)', text: 'CLI 从不猜测“历史上的最新 Tag”，只认精确指向 HEAD 的版本 Tag；本地演练请用 --snapshot。' },
    { error: 'Tag "wrongtag" is not <skill>/vX.Y.Z or vX.Y.Z.', text: 'Tag 必须符合严格 SemVer 格式；多 Skill 仓库中无前缀的 vX.Y.Z 会被直接拒绝。' },
    { error: 'Lint found blocking diagnostics.', text: '发布前强制 Lint 门禁，任意 Error 立即中止；配置 skill.lint.strict: true 后 Warning 同样阻断。' },
  ],
  nextEyebrow: '下一步',
  nextTitle: '发布之后',
  nextSteps: [
    { title: '快速开始', text: '五分钟，跑通你的第一个可发布 Skill。', href: '/quickstart' },
    { title: '发布产物格式参考', text: 'Tag 语法、文件过滤管道与归档结构规范。', href: '/docs/reference/release-format' },
  ],
};

const en: Copy = {
  badge: 'Release · Reproducible releases',
  heroTitle: (
    <>
      Ship reproducible releases from{' '}
      <br className="hidden md:block" />
      Git tags <span className="text-brand-mint-ink dark:text-brand-mint">without touching SKILL.md</span>.
    </>
  ),
  heroText:
    'Rehearse locally with a zero-config snapshot, cut an independent git tag for real releases, and produce deterministic archives, checksums and multi-upstream artifacts in one build.',
  invariantsEyebrow: '01 · Two core invariants',
  invariantsHeading: 'No release ever crosses these two lines',
  invariants: [
    {
      no: '01',
      title: 'Zero body intrusion',
      text: 'Versions live only in independent git tags (<skill>/vX.Y.Z). release never rewrites SKILL.md and never creates bump commits; lint --fix only repairs safe frontmatter and script permissions, atomically.',
    },
    {
      no: '02',
      title: 'Offline determinism',
      text: 'The same source produces byte-identical archives and checksums on any machine: pinned archive timestamps, deterministic ordering, one shared file funnel. Releases are gated on lint first.',
    },
  ],
  modesEyebrow: '02 · Two modes, know them first',
  modesHeading: 'Snapshot rehearsal vs real release, side by side',
  modes: [
    {
      name: 'Local snapshot',
      tag: '--snapshot',
      tone: 'snapshot',
      points: [
        'Runs zero-config, no agore.yaml required',
        'No tag needed, dirty workspace is fine',
        'Pinned version v0.0.0-snapshot',
        'Never uploads to any remote',
      ],
    },
    {
      name: 'Real release',
      tag: '<skill>/vX.Y.Z',
      tone: 'real',
      points: [
        'HEAD must carry an exact version tag (or pass --tag)',
        'Workspace must be clean',
        'Requires agore.yaml',
        'Publishes to GitHub Releases / ClawHub per publishers',
      ],
    },
  ],
  modesNote: 'Rehearse the full bundle and checksum flow in snapshot mode before every real tag.',
  pipelineEyebrow: '03 · Four-step release pipeline',
  pipelineHeading: 'From local rehearsal to multi-upstream distribution',
  steps: [
    { title: 'Rehearse with a snapshot', text: 'Bundle into dist/ with zero config and verify the archive layout and checksums.', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
    { title: 'Tag independently', text: 'Tag the exact version for the skill and push it, e.g. demo-skill/v1.2.0.', command: 'git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0' },
    { title: 'Lint gate & deterministic bundle', text: 'release runs the lint gate first (any error aborts), then writes four deterministic artifacts.', command: 'agore-skill release' },
    { title: 'Publish to GitHub Releases / ClawHub', text: 'Uploads run in agore.yaml publishers order; snapshot mode never uploads.' },
  ],
  artifactsHeading: 'One build, four artifacts',
  artifacts: [
    { file: '<skill>_<version>.zip', desc: 'Zip archive whose top-level directory is <skill>/' },
    { file: '<skill>_<version>.tar.gz', desc: 'Gzipped tar archive with the identical layout' },
    { file: '<skill>_<version>_checksums.txt', desc: 'SHA-256 checksums for both archives, sha256sum -c compatible' },
    { file: '<skill>_<version>_CHANGELOG.md', desc: 'Consumer install command plus commits scoped to the skill directory' },
  ],
  publishersCaption: 'agore.yaml · skill.release.publishers',
  guardrailsEyebrow: '04 · Safety guardrails',
  guardrailsHeading: 'The CLI hits the brakes for you',
  guardrails: [
    { error: 'Working tree is not clean; commit or stash changes before releasing x', text: 'Real releases require a clean workspace; commit or stash first so a tag maps to one exact commit snapshot.' },
    { error: 'No exact tag on HEAD (use --tag or --snapshot)', text: 'The CLI never guesses the “latest tag”; it only accepts a version tag pointing exactly at HEAD. Use --snapshot to rehearse.' },
    { error: 'Tag "wrongtag" is not <skill>/vX.Y.Z or vX.Y.Z.', text: 'Tags must follow strict SemVer; bare vX.Y.Z is rejected in multi-skill workspaces outright.' },
    { error: 'Lint found blocking diagnostics.', text: 'Every release is gated on lint and aborts on any error; with skill.lint.strict: true, warnings block too.' },
  ],
  nextEyebrow: 'Next steps',
  nextTitle: 'After the release',
  nextSteps: [
    { title: 'Quickstart', text: 'Ship your first reproducible Skill in five minutes.', href: '/quickstart' },
    { title: 'Release format reference', text: 'Tag syntax, the file funnel and archive layout rules.', href: '/docs/reference/release-format' },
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
    title: zhLang ? 'Release · 可复现发布' : 'Release — reproducible releases',
    description: zhLang
      ? '本地快照零配置演练，独立 Git Tag 正式打包，一次构建生成确定性归档、校验和与多上游发布产物。'
      : 'Zero-config snapshot rehearsals, independent git-tag releases, and deterministic archives with checksums for multiple upstreams.',
    alternates: {
      canonical: `/${lang}/release`,
      languages: { en: '/en/release', zh: '/zh/release', 'x-default': '/en/release' },
    },
  };
}

export default async function ReleasePage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;

  const publishersYaml = `# agore.yaml
skill:
  release:
    publishers:
      - type: github
      # 可选：启用 ClawHub 注册表发布（通过 HTTPS 使用 CLAWHUB_TOKEN）
      # - type: clawhub
      #   slug: my-skill   # 可选，覆盖注册表中的 Skill slug`;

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

      {/* 01 · Two invariants */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.invariantsEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.invariantsHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-2">
            {t.invariants.map((invariant) => (
              <div
                key={invariant.no}
                className="brand-panel flex flex-col gap-4 border-l-2 border-l-brand-mint p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="font-mono text-[13px] font-semibold tracking-[0.16em] text-brand-mint-ink uppercase dark:text-brand-mint">
                  {invariant.no}
                </span>
                <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{invariant.title}</h3>
                <p className="text-[15px] leading-7 text-muted-foreground">{invariant.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* 02 · Two modes */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.modesEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.modesHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-2">
            {t.modes.map((mode) => (
              <div
                key={mode.tag}
                className={cn(
                  'brand-panel flex flex-col gap-4 p-6',
                  mode.tone === 'real' && 'border-l-2 border-l-brand-mint',
                )}
              >
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                  <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{mode.name}</h3>
                  <span className="font-mono text-[13px] font-medium text-brand-mint-ink dark:text-brand-mint">
                    {mode.tag}
                  </span>
                </div>
                <ul className="flex flex-col gap-2">
                  {mode.points.map((point) => (
                    <li key={point} className="flex items-start gap-2 text-[15px] leading-relaxed text-muted-foreground">
                      <span className="mt-2 size-1.5 shrink-0 bg-brand-mint" aria-hidden="true" />
                      {point}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
          <p className="mt-4 text-[15px] leading-relaxed text-muted-foreground">{t.modesNote}</p>
        </div>
      </section>

      {/* 03 · Four-step pipeline */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.pipelineEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.pipelineHeading}</h2>
          </div>
          <ol className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {t.steps.map((step, index) => (
              <li key={step.title} className="brand-panel flex flex-col gap-3 p-6">
                <span className="flex items-center gap-2 font-mono text-[13px] font-semibold tracking-[0.16em] text-brand-mint-ink uppercase dark:text-brand-mint">
                  {String(index + 1).padStart(2, '0')}
                  {index < t.steps.length - 1 ? (
                    <ArrowRight className="size-3.5 text-muted-foreground" aria-hidden="true" />
                  ) : null}
                </span>
                <h3 className="text-[15px] font-semibold">{step.title}</h3>
                <p className="text-[15px] leading-relaxed text-muted-foreground">{step.text}</p>
                {step.command ? (
                  <code className="mt-auto border border-border bg-muted/50 px-2 py-1.5 font-mono text-[13px] leading-relaxed text-foreground/85 [overflow-wrap:anywhere]">
                    {step.command}
                  </code>
                ) : null}
              </li>
            ))}
          </ol>

          <div className="mt-12 grid gap-8 lg:grid-cols-2">
            <div>
              <h3 className="h3-display mb-4">{t.artifactsHeading}</h3>
              <div className="brand-panel overflow-hidden">
                {t.artifacts.map((artifact, index) => (
                  <div
                    key={artifact.file}
                    className={cn(
                      'flex flex-col gap-1 p-4 sm:flex-row sm:items-baseline sm:gap-3',
                      index > 0 && 'border-t border-border',
                    )}
                  >
                    <span className="flex shrink-0 items-center gap-1.5 font-mono text-[13px] font-semibold">
                      <FileArchive className="size-3.5 text-brand-mint-ink dark:text-brand-mint" aria-hidden="true" />
                      {artifact.file}
                    </span>
                    <span className="text-[15px] leading-relaxed text-muted-foreground">{artifact.desc}</span>
                  </div>
                ))}
              </div>
              <Terminal
                dark
                title="agore-skill release --skill demo-skill --snapshot --clean"
                className="my-6 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              >
                <TerminalLine type="command">agore-skill release --skill demo-skill --snapshot --clean</TerminalLine>
                <TerminalLine type="output" tone="success">✓ Bundled demo-skill v0.0.0-snapshot</TerminalLine>
                <TerminalLine type="output" tone="success">  /path/to/demo-repo/dist/demo-skill_v0.0.0-snapshot.zip</TerminalLine>
                <TerminalLine type="output" tone="success">  /path/to/demo-repo/dist/demo-skill_v0.0.0-snapshot.tar.gz</TerminalLine>
                <TerminalLine type="output" tone="success">  /path/to/demo-repo/dist/demo-skill_v0.0.0-snapshot_checksums.txt</TerminalLine>
                <TerminalLine type="output" tone="success">  /path/to/demo-repo/dist/demo-skill_v0.0.0-snapshot_CHANGELOG.md</TerminalLine>
              </Terminal>
            </div>
            <div>
              <h3 className="h3-display mb-4">{t.publishersCaption}</h3>
              <CodePanel title="agore.yaml" code={publishersYaml}>
                <pre className="font-mono text-[0.8125rem] leading-relaxed whitespace-pre text-[#C9CFD9]">
                  {publishersYaml}
                </pre>
              </CodePanel>
              <VhsDemo
                name="lint-release"
                caption={
                  lang === 'zh'
                    ? '从严格 Lint 到本地快照打包与校验和检查的完整过程。'
                    : 'From strict lint to snapshot bundling and checksum verification.'
                }
                alt={
                  lang === 'zh'
                    ? '终端录屏：依次执行 agore-skill lint --strict、agore-skill release --skill demo-skill --snapshot --clean、ls dist/ 以及查看 SHA-256 校验和文件。'
                    : 'Terminal recording: agore-skill lint --strict, then a snapshot release into dist/, listing artifacts and SHA-256 checksums.'
                }
                className="mb-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              />
            </div>
          </div>
        </div>
      </section>

      {/* 04 · Guardrails */}
      <section className="border-t border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.guardrailsEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.guardrailsHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-2">
            {t.guardrails.map((guardrail) => (
              <div key={guardrail.error} className="brand-panel flex flex-col gap-3 p-6">
                <p className="font-mono text-[13px] leading-relaxed font-medium break-words text-[#A03040] dark:text-[#F08C98]">
                  {guardrail.error}
                </p>
                <p className="text-[15px] leading-relaxed text-muted-foreground">{guardrail.text}</p>
              </div>
            ))}
          </div>
          <div className="mt-6 grid gap-4 sm:grid-cols-3">
            {[
              { Icon: GitBranch, label: lang === 'zh' ? '独立 Tag 命名空间' : 'Independent tag namespaces' },
              { Icon: PackageCheck, label: lang === 'zh' ? '字节级一致的产物' : 'Byte-identical artifacts' },
              { Icon: ShieldCheck, label: lang === 'zh' ? '发布前 Lint 门禁' : 'Lint gate before release' },
            ].map(({ Icon, label }) => (
              <div key={label} className="brand-panel flex items-center gap-3 p-4">
                <span className="flex size-9 shrink-0 items-center justify-center border border-[#0A6B4A]/20 bg-brand-mint-soft text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                  <Icon className="size-4" aria-hidden="true" />
                </span>
                <span className="text-[15px] font-medium">{label}</span>
              </div>
            ))}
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
