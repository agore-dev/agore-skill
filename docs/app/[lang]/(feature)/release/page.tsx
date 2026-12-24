import Link from 'next/link';
import type { Metadata } from 'next';
import { ArrowRight } from 'lucide-react';
import { VhsDemo } from '@/components/vhs-demo';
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
  promiseEyebrow: string;
  promiseHeading: string;
  promises: { title: string; text: string }[];
  modesEyebrow: string;
  modesHeading: string;
  snapshot: { name: string; tag: string; text: string };
  real: { name: string; tag: string; text: string };
  flowEyebrow: string;
  flowHeading: string;
  steps: { title: string; text: string; command?: string }[];
  demoTabs: { artifacts: string; config: string; recording: string };
  artifacts: { file: string; desc: string }[];
  guardrailEyebrow: string;
  guardrailHeading: string;
  guardrails: { title: string; text: string }[];
  nextTitle: string;
  nextSteps: { title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'RELEASE',
  heroTitle: '打一个 Tag，自动打包、验真并上架多平台。',
  heroText:
    '不用再手工压缩文件夹、手写变更日志、逐个平台上传。给目标 Skill 打上版本 Tag，自动跑完质量检查、产出标准归档与 SHA-256 校验和，并同步发布到 GitHub Releases 和 ClawHub。',
  primaryCta: '先在本地试打一包',
  secondaryCta: '查阅发布格式参考',
  promiseEyebrow: '核心收益',
  promiseHeading: '把重复劳动和发版事故，一起交出去。',
  promises: [
    {
      title: '一处发版，多平台上架',
      text: '一次执行自动产出 zip、tar.gz、SHA-256 校验和与按目录提取的 Changelog，直接推送到 GitHub Releases 与 ClawHub，不用各处复制粘贴。',
    },
    {
      title: 'Monorepo 各发各的，互不捆绑',
      text: '一个仓库维护十几个 Skill？用 demo-skill/v1.2.0 这样的独立 Tag 各自演进版本，改哪个发哪个，既不牵连别的 Skill，也不用修改 SKILL.md 制造脏提交。',
    },
    {
      title: '每次发出去的包，都经得起复核',
      text: '发版前自动过 Lint 门禁、锁定精确提交；同一份源码在本地和 CI 产出字节级一致的归档与校验和，下载方随时可验真、可回滚。',
    },
  ],
  modesEyebrow: '两种模式',
  modesHeading: '正式上架前，先打一包本地快照看个明白。',
  snapshot: {
    name: '本地快照',
    tag: '--snapshot',
    text: '不用配 agore.yaml，也不用打 Tag，几秒钟在 dist/ 生成完整预览包，放心核对打包清单、排除规则和校验和，绝不会误传远端。',
  },
  real: {
    name: '正式发布',
    tag: '<skill>/vX.Y.Z',
    text: '代码提交干净并打好语义化版本 Tag 后，自动通过 Lint 门禁并将产物同步推送至配置好的发布渠道。',
  },
  flowEyebrow: '发布流程',
  flowHeading: '四步走完一次安心的发布。',
  steps: [
    { title: '本地快照演练', text: '先在 dist/ 生成预览包，检查文件清单与校验和。', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
    { title: '打独立版本 Tag', text: '为当前提交打上语义化 Tag 并推送到远端。', command: 'git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0' },
    { title: '门禁与确定性打包', text: '自动校验 Lint，生成 zip、tar.gz、checksums 与 Changelog 四个产物。', command: 'agore-skill release' },
    { title: '多上游同步发布', text: '按配置把同一套构建产物发布到 GitHub Releases 与 ClawHub。' },
  ],
  demoTabs: { artifacts: '打包产物预览', config: '配置发布目标 (agore.yaml)', recording: '真实录屏' },
  artifacts: [
    { file: 'demo-skill_v0.0.0-snapshot.zip', desc: '顶层目录为 demo-skill/ 的 Zip 归档' },
    { file: 'demo-skill_v0.0.0-snapshot.tar.gz', desc: '结构相同的 Gzipped Tar 归档' },
    { file: 'demo-skill_v0.0.0-snapshot_checksums.txt', desc: '两个归档的 SHA-256 校验和，兼容 sha256sum -c' },
    { file: 'demo-skill_v0.0.0-snapshot_CHANGELOG.md', desc: '消费端安装命令与限定在该 Skill 目录下的提交列表' },
  ],
  guardrailEyebrow: '安全护栏',
  guardrailHeading: '宁可提前中止，也不发出去一份坏包。',
  guardrails: [
    { title: '工作区有未提交改动', text: '正式发版前检测到未提交文件会立刻停止，确保版本 Tag 与打包内容严格一致。' },
    { title: 'Tag 不精确或格式不合规', text: '绝不猜测“历史上的最新 Tag”，只认精确指向当前提交且符合 SemVer 的版本 Tag。' },
    { title: '发版前 Lint 门禁未通过', text: '任何 Error（开启 strict 后包括 Warning）都会在打包上传前直接拦截。' },
  ],
  nextTitle: '发布之后',
  nextSteps: [
    { title: '五分钟快速开始', text: '从安装 CLI 到打出第一个本地快照包。', href: '/quickstart' },
    { title: '查阅发布产物格式', text: '查看 Tag 语法、文件过滤管道与校验和细则。', href: '/docs/reference/release-format' },
  ],
};

const en: Copy = {
  badge: 'RELEASE',
  heroTitle: 'Push one tag. Package, verify, and ship everywhere.',
  heroText:
    'Stop zipping folders, drafting changelogs, and uploading to registries by hand. Push a version tag to lint, build deterministic archives with SHA-256 checksums, and publish straight to GitHub Releases and ClawHub.',
  primaryCta: 'Try a local snapshot',
  secondaryCta: 'See the release format',
  promiseEyebrow: 'WHY AUTOMATE RELEASES',
  promiseHeading: 'Eliminate manual packaging and broken releases.',
  promises: [
    {
      title: 'One release, every platform',
      text: 'One run generates zip, tar.gz, SHA-256 checksums, and a scoped changelog, then publishes to GitHub Releases and ClawHub in sync.',
    },
    {
      title: 'Independent versions per Skill',
      text: 'Maintaining a dozen Skills in one repo? Tag each Skill independently (like demo-skill/v1.2.0) without bumping unrelated Skills or dirtying SKILL.md with version commits.',
    },
    {
      title: 'Every artifact is verifiable',
      text: 'Lint gates run automatically before upload, and bit-for-bit identical builds mean every archive can be verified locally, in CI, or rolled back with confidence.',
    },
  ],
  modesEyebrow: 'TWO MODES',
  modesHeading: 'Inspect a local snapshot before anything goes public.',
  snapshot: {
    name: 'Local snapshot',
    tag: '--snapshot',
    text: 'No agore.yaml and no tag required — a full preview package lands in dist/ in seconds, so you can verify the file list, excludes, and checksums without ever touching a remote.',
  },
  real: {
    name: 'Real release',
    tag: '<skill>/vX.Y.Z',
    text: 'With a clean workspace and a semantic version tag, the lint gate runs automatically and the artifacts publish to every configured channel.',
  },
  flowEyebrow: 'WORKFLOW',
  flowHeading: 'Four steps to a confident release.',
  steps: [
    { title: 'Rehearse with a snapshot', text: 'Build a preview package into dist/ and check the file list and checksums.', command: 'agore-skill release --skill demo-skill --snapshot --clean' },
    { title: 'Tag the exact version', text: 'Tag the current commit with a semantic version and push it.', command: 'git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0' },
    { title: 'Gate and deterministic bundle', text: 'Lint runs automatically, then four artifacts are written: zip, tar.gz, checksums, and changelog.', command: 'agore-skill release' },
    { title: 'Publish to every upstream', text: 'Ship the same build to GitHub Releases and ClawHub per configuration.' },
  ],
  demoTabs: { artifacts: 'Artifact preview', config: 'Publish targets (agore.yaml)', recording: 'Real recording' },
  artifacts: [
    { file: 'demo-skill_v0.0.0-snapshot.zip', desc: 'Zip archive with demo-skill/ as the top-level directory' },
    { file: 'demo-skill_v0.0.0-snapshot.tar.gz', desc: 'Gzipped tar archive with the identical layout' },
    { file: 'demo-skill_v0.0.0-snapshot_checksums.txt', desc: 'SHA-256 checksums for both archives, sha256sum -c compatible' },
    { file: 'demo-skill_v0.0.0-snapshot_CHANGELOG.md', desc: 'Consumer install command plus commits scoped to the skill directory' },
  ],
  guardrailEyebrow: 'SAFETY GUARDRAILS',
  guardrailHeading: 'Abort early rather than ship a broken archive.',
  guardrails: [
    { title: 'Uncommitted changes in the workspace', text: 'A real release stops the moment uncommitted files are detected, so the version tag matches the packaged content exactly.' },
    { title: 'Missing or malformed tag', text: 'The CLI never guesses the “latest tag”; only an exact SemVer tag pointing at the current commit is accepted.' },
    { title: 'Lint gate failing before release', text: 'Any error — warnings too, with strict enabled — blocks packaging and uploading before anything ships.' },
  ],
  nextTitle: 'After the release',
  nextSteps: [
    { title: 'Five-minute quickstart', text: 'From installing the CLI to your first local snapshot.', href: '/quickstart' },
    { title: 'Release format reference', text: 'Tag syntax, the file funnel, and checksum rules.', href: '/docs/reference/release-format' },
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
    title: zhLang ? 'Release · 打一个 Tag 自动打包、验真并上架多平台' : 'Release — push one tag, ship everywhere',
    description: zhLang
      ? '不用再手工压缩文件夹、手写变更日志、逐个平台上传。给目标 Skill 打上版本 Tag，自动跑完质量检查、产出标准归档与 SHA-256 校验和，并同步发布到 GitHub Releases 和 ClawHub。'
      : 'Stop zipping folders, drafting changelogs, and uploading to registries by hand. Push a version tag to lint, build deterministic archives with SHA-256 checksums, and publish straight to GitHub Releases and ClawHub.',
    alternates: {
      canonical: `/${lang}/release`,
      languages: { en: '/en/release', zh: '/zh/release', 'x-default': '/en/release' },
    },
  };
}

const publishersYaml = `# agore.yaml
skill:
  release:
    publishers:
      - type: github
      # 可选：启用 ClawHub 注册表发布（通过 HTTPS 使用 CLAWHUB_TOKEN）
      # - type: clawhub
      #   slug: my-skill   # 可选，覆盖注册表中的 Skill slug`;

export default async function ReleasePage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;
  const zhLang = lang === 'zh';

  const artifactPreview = (
    <ul className="flex flex-col px-6 py-2">
      {t.artifacts.map((artifact) => (
        <li
          key={artifact.file}
          className="flex flex-col gap-1 border-b border-[#2A2F3B]/60 py-3 last:border-b-0 sm:flex-row sm:items-baseline sm:gap-3"
        >
          <span className="shrink-0 font-mono text-[13px] font-semibold break-all text-[#8be0c0]">
            {artifact.file}
          </span>
          <span className="text-[14px] leading-relaxed text-[#C9CFD9]">{artifact.desc}</span>
        </li>
      ))}
    </ul>
  );

  const configPanel = <HighlightedCode code={publishersYaml} lang="yaml" />;

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero */}
      <section>
        <div className="relative overflow-hidden border-b border-border">
          <div className="surface-grid pointer-events-none absolute inset-0 opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_92%)]" aria-hidden="true" />
          <div className="relative z-10 mx-auto flex max-w-4xl flex-col items-center gap-6 px-6 pt-16 pb-12 text-center md:pt-24">
            <HeroBadge>{t.badge}</HeroBadge>
            <h1 className="display display-hero max-w-5xl">{t.heroTitle}</h1>
            <p className="max-w-2xl text-[18px] leading-[1.75] text-muted-foreground">{t.heroText}</p>
            <div className="mt-2 flex flex-wrap items-center justify-center gap-3">
              <a href="#workflow" className={brandButton}>
                {t.primaryCta}
                <ArrowRight className="size-4" aria-hidden="true" />
              </a>
              <Link href={`/${lang}/docs/reference/release-format`} className={outlineButton}>
                {t.secondaryCta}
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* 01 · Core guarantees */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.promiseEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.promiseHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.promises.map((promise) => (
              <div
                key={promise.title}
                className="brand-panel flex flex-col gap-3 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{promise.title}</h3>
                <p className="text-[15px] leading-7 text-muted-foreground">{promise.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* 02 · Release modes */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.modesEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.modesHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-2">
            {[t.snapshot, t.real].map((mode, index) => (
              <div
                key={mode.tag}
                className={
                  index === 1
                    ? 'brand-panel flex flex-col gap-4 border-l-2 border-l-brand-mint p-6'
                    : 'brand-panel flex flex-col gap-4 p-6'
                }
              >
                <div className="flex flex-wrap items-baseline justify-between gap-2">
                  <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{mode.name}</h3>
                  <span
                    className={
                      index === 1
                        ? 'border border-[#0A6B4A]/30 bg-brand-mint-soft px-1.5 py-0.5 font-mono text-[13px] leading-none text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]'
                        : 'border border-border px-1.5 py-0.5 font-mono text-[13px] leading-none text-muted-foreground'
                    }
                  >
                    {mode.tag}
                  </span>
                </div>
                <p className="text-[15px] leading-7 text-foreground/90">{mode.text}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* 03 · Workflow */}
      <section id="workflow" className="bg-background scroll-mt-16">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.flowEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.flowHeading}</h2>
          </div>
          <ol className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {t.steps.map((step, index) => (
              <li key={step.title} className="brand-panel flex flex-col gap-3 p-6">
                <span className="font-mono text-[13px] font-semibold tracking-[0.16em] text-brand-mint-ink uppercase dark:text-brand-mint">
                  {String(index + 1).padStart(2, '0')}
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
          <DarkWindow
            className="mt-10"
            label={zhLang ? '发布演示切换' : 'Release demo tabs'}
            tabs={[
              { id: 'artifacts', label: t.demoTabs.artifacts, hash: 'artifacts', content: artifactPreview },
              {
                id: 'config',
                label: t.demoTabs.config,
                hash: 'publishers',
                code: publishersYaml,
                content: configPanel,
              },
              {
                id: 'recording',
                label: t.demoTabs.recording,
                hash: 'demo',
                content: (
                  <div className="p-2">
                    <VhsDemo
                      name="lint-release"
                      alt={
                        zhLang
                          ? '终端录屏：依次执行 agore-skill lint --strict、agore-skill release --skill demo-skill --snapshot --clean、ls dist/ 以及查看 SHA-256 校验和文件。'
                          : 'Terminal recording: agore-skill lint --strict, then a snapshot release into dist/, listing artifacts and SHA-256 checksums.'
                      }
                      className="my-0 border-transparent"
                    />
                  </div>
                ),
              },
            ]}
          />
        </div>
      </section>

      {/* 04 · Guardrails */}
      <section className="border-t border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.guardrailEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.guardrailHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.guardrails.map((guardrail, index) => (
              <div
                key={guardrail.title}
                className="brand-panel flex flex-col gap-3 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
              >
                <span className="font-mono text-[13px] font-semibold tracking-[0.16em] text-brand-mint-ink uppercase dark:text-brand-mint">
                  {String(index + 1).padStart(2, '0')}
                </span>
                <h3 className="text-[15px] font-semibold">{guardrail.title}</h3>
                <p className="text-[15px] leading-relaxed text-muted-foreground">{guardrail.text}</p>
              </div>
            ))}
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
