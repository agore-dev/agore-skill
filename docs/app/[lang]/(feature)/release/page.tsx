import Link from 'next/link';
import type { Metadata } from 'next';
import { ArrowDown, ArrowRight, GitBranch, PackageCheck, UploadCloud } from 'lucide-react';
import { VhsDemo } from '@/components/vhs-demo';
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
  pipeline: { cmd: string; desc: string }[];
  highlightsEyebrow: string;
  highlightsHeading: string;
  highlights: { icon: 'upload' | 'branch' | 'snapshot'; title: string; text: string }[];
  practiceEyebrow: string;
  practiceHeading: string;
  practiceLede: string;
  stepStrip: string[];
  demoTabs: { artifacts: string; config: string; recording: string };
  artifacts: { file: string; desc: string }[];
  nextCards: { eyebrow: string; title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'RELEASE',
  heroTitle: (
    <>
      打一个 Tag，
      <span className="inline-block">自动打包上架。</span>
    </>
  ),
  heroText: '自动通过 Lint、生成可校验归档与 Changelog，同步推送多平台。',
  primaryCta: '本地试打快照',
  secondaryCta: '发布参考',
  pipeline: [
    { cmd: 'git tag demo-skill/v1.2.0', desc: '独立语义化版本' },
    { cmd: 'agore-skill lint', desc: '自动门禁 · 0 errors' },
    { cmd: '4 份确定性产物', desc: '.zip · .tar.gz · checksums · CHANGELOG' },
    { cmd: 'GitHub Releases + ClawHub', desc: '多平台同步上架' },
  ],
  highlightsEyebrow: '核心特性',
  highlightsHeading: '省去重复打包与版本冲突',
  highlights: [
    {
      icon: 'upload',
      title: '多平台同步上架',
      text: '自动产出归档、SHA-256 与按目录提取的 Changelog，同步推 GitHub Releases 与 ClawHub，并可按 owner 发布到 ClawHub 组织命名空间。',
    },
    {
      icon: 'branch',
      title: 'Monorepo 独立发版',
      text: '用 <skill>/vX.Y.Z 各自演进版本，不改 SKILL.md，互不牵连。',
    },
    {
      icon: 'snapshot',
      title: '先快照，再上架',
      text: '--snapshot 仅在本地 dist/ 预演清单与校验和，确认无误再打 Tag 发布。',
    },
  ],
  practiceEyebrow: '发布实景',
  practiceHeading: '产物、配置与真实录屏',
  practiceLede: '切页查看产物清单、发布配置与终端实录。',
  stepStrip: ['--snapshot 预演', '推送版本 Tag', '门禁与确定性打包', '同步推送多平台'],
  demoTabs: { artifacts: '打包产物预览', config: '配置发布目标 (agore.yaml)', recording: '真实录屏' },
  artifacts: [
    { file: 'demo-skill_v0.0.0-snapshot.zip', desc: '顶层目录为 demo-skill/ 的 Zip 归档' },
    { file: 'demo-skill_v0.0.0-snapshot.tar.gz', desc: '结构相同的 Gzipped Tar 归档' },
    { file: 'demo-skill_v0.0.0-snapshot_checksums.txt', desc: '两个归档的 SHA-256 校验和，兼容 sha256sum -c' },
    { file: 'demo-skill_v0.0.0-snapshot_CHANGELOG.md', desc: '消费端安装命令与限定在该 Skill 目录下的提交列表' },
  ],
  nextCards: [
    { eyebrow: '下一步', title: '快速开始', text: '五分钟，跑通检查与打包。', href: '/quickstart' },
    { eyebrow: '深入参考', title: '发布格式参考', text: '归档命名、校验和与 Changelog 规则。', href: '/docs/reference/release-format' },
  ],
};

const en: Copy = {
  badge: 'RELEASE',
  heroTitle: 'Tag once. Package, verify, and publish.',
  heroText: 'Run lint, build verifiable archives and changelogs, and publish to multiple registries.',
  primaryCta: 'Try local snapshot',
  secondaryCta: 'Release Reference',
  pipeline: [
    { cmd: 'git tag demo-skill/v1.2.0', desc: 'Scoped semver tag' },
    { cmd: 'agore-skill lint', desc: 'Lint gate · 0 errors' },
    { cmd: '4 deterministic files', desc: '.zip · .tar.gz · checksums · CHANGELOG' },
    { cmd: 'GitHub Releases + ClawHub', desc: 'Multi-registry publish' },
  ],
  highlightsEyebrow: 'HIGHLIGHTS',
  highlightsHeading: 'No manual archives. No version coupling.',
  highlights: [
    {
      icon: 'upload',
      title: 'Publish once, ship everywhere',
      text: 'Generate archives, SHA-256 checksums, and scoped changelogs for GitHub Releases and ClawHub, with optional owner handles for organization publishing.',
    },
    {
      icon: 'branch',
      title: 'Independent monorepo versioning',
      text: 'Version each Skill via <skill>/vX.Y.Z tags without editing SKILL.md.',
    },
    {
      icon: 'snapshot',
      title: 'Preview with local snapshots',
      text: 'Run --snapshot to verify manifests and checksums in dist/ before tagging.',
    },
  ],
  practiceEyebrow: 'IN PRACTICE',
  practiceHeading: 'Artifacts, config, and live recording',
  practiceLede: 'Inspect build outputs, agore.yaml publishers, and the terminal demo.',
  stepStrip: ['--snapshot dry run', 'Push version tag', 'Lint & pack', 'Publish upstream'],
  demoTabs: { artifacts: 'Artifact preview', config: 'Publish targets (agore.yaml)', recording: 'Real recording' },
  artifacts: [
    { file: 'demo-skill_v0.0.0-snapshot.zip', desc: 'Zip archive with demo-skill/ as the top-level directory' },
    { file: 'demo-skill_v0.0.0-snapshot.tar.gz', desc: 'Gzipped tar archive with the identical layout' },
    { file: 'demo-skill_v0.0.0-snapshot_checksums.txt', desc: 'SHA-256 checksums for both archives, sha256sum -c compatible' },
    { file: 'demo-skill_v0.0.0-snapshot_CHANGELOG.md', desc: 'Consumer install command plus commits scoped to the skill directory' },
  ],
  nextCards: [
    { eyebrow: 'NEXT', title: 'Quickstart', text: 'Lint and package in five minutes.', href: '/quickstart' },
    { eyebrow: 'REFERENCE', title: 'Release Format Reference', text: 'Archive naming, checksums, and changelog specs.', href: '/docs/reference/release-format' },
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

const highlightIcons = {
  upload: UploadCloud,
  branch: GitBranch,
  snapshot: PackageCheck,
};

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
    title: zhLang ? 'Release · 打一个 Tag，自动打包上架' : 'Release — tag once, package, verify, and publish',
    description: zhLang
      ? '自动通过 Lint、生成可校验归档与 Changelog，同步推送多平台。'
      : 'Run lint, build verifiable archives and changelogs, and publish to multiple registries.',
    alternates: {
      canonical: `/${lang}/release`,
      languages: { en: '/en/release', zh: '/zh/release', 'x-default': '/en/release' },
    },
  };
}

const publishersYaml = (zh: boolean) => `# agore.yaml
skill:
  release:
    publishers:
      - type: github
${zh ? '      # 可选：启用 ClawHub 注册表发布（通过 HTTPS 使用 CLAWHUB_TOKEN）' : '      # Optional: enable ClawHub registry publishing (HTTPS with CLAWHUB_TOKEN)'}
      # - type: clawhub
${zh ? '      #   slug: my-skill     # 可选，覆盖注册表中的 Skill slug\n      #   owner: agore-dev   # 可选，发布到组织命名空间（允许前导 @）' : '      #   slug: my-skill     # optional registry slug override\n      #   owner: agore-dev   # optional organization namespace (leading @ allowed)'}`;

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

  const configPanel = <HighlightedCode code={publishersYaml(zhLang)} lang="yaml" />;

  return (
    <main className="flex flex-1 flex-col">
      {/* Hero with pipeline */}
      <section>
        <div className="relative overflow-hidden border-b border-border">
          <div className="surface-grid pointer-events-none absolute inset-0 opacity-45 [mask-image:linear-gradient(to_bottom,black,transparent_92%)]" aria-hidden="true" />
          <div className="relative z-10 mx-auto flex max-w-4xl flex-col items-center gap-6 px-6 pt-16 pb-12 text-center md:pt-24">
            <HeroBadge>{t.badge}</HeroBadge>
            <h1 className="display display-hero max-w-4xl">{t.heroTitle}</h1>
            <p className="max-w-2xl text-[18px] leading-[1.75] text-muted-foreground">{t.heroText}</p>
            <div className="mt-2 flex flex-wrap items-center justify-center gap-3">
              <a href="#artifacts" className={brandButton}>
                {t.primaryCta}
                <ArrowRight className="size-4" aria-hidden="true" />
              </a>
              <Link href={`/${lang}/docs/reference/release-format`} className={outlineButton}>
                {t.secondaryCta}
              </Link>
            </div>
            <div className="brand-panel mt-6 flex w-full max-w-4xl flex-col gap-3 p-5 text-start md:flex-row md:items-stretch md:gap-0 md:p-0">
              {t.pipeline.map((node, index) => (
                <div key={node.cmd} className="flex items-center gap-3 md:flex-1">
                  <div
                    className={
                      index === t.pipeline.length - 1
                        ? 'min-w-0 flex-1 border border-[#0A6B4A]/30 bg-brand-mint-soft p-4 dark:bg-brand-mint-soft/30'
                        : 'min-w-0 flex-1 p-4'
                    }
                  >
                    <p className="font-mono text-[13px] font-semibold break-words text-foreground">{node.cmd}</p>
                    <p className="mt-1 text-[13px] leading-relaxed text-muted-foreground">{node.desc}</p>
                  </div>
                  {index < t.pipeline.length - 1 ? (
                    <>
                      <ArrowRight className="hidden size-4 shrink-0 text-brand-mint-ink md:block dark:text-brand-mint" aria-hidden="true" />
                      <ArrowDown className="mx-auto size-4 shrink-0 text-brand-mint-ink md:hidden dark:text-brand-mint" aria-hidden="true" />
                    </>
                  ) : null}
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* 01 · Highlights */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.highlightsEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.highlightsHeading}</h2>
          </div>
          <div className="grid gap-4 md:grid-cols-3">
            {t.highlights.map((highlight) => {
              const Icon = highlightIcons[highlight.icon];
              return (
                <div
                  key={highlight.title}
                  className="brand-panel flex flex-col gap-3 p-6 transition-[transform,border-color] duration-200 motion-reduce:transition-none hover:-translate-y-1 hover:border-foreground/25 motion-reduce:hover:translate-y-0"
                >
                  <Icon className="size-5 text-brand-mint-ink dark:text-brand-mint" aria-hidden="true" />
                  <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{highlight.title}</h3>
                  <p className="text-[15px] leading-7 text-muted-foreground">{highlight.text}</p>
                </div>
              );
            })}
          </div>
        </div>
      </section>

      {/* 02 · In practice */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-6 flex flex-col gap-3">
            <Eyebrow>{t.practiceEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.practiceHeading}</h2>
            <p className="lede">{t.practiceLede}</p>
          </div>
          <ol className="mb-8 flex flex-wrap items-center gap-x-5 gap-y-2">
            {t.stepStrip.map((step, index) => (
              <li key={step} className="flex items-center gap-5">
                <span className="font-mono text-[13px] font-medium text-muted-foreground">
                  <span className="text-brand-mint-ink dark:text-brand-mint">{String(index + 1).padStart(2, '0')}</span>
                  {' · '}
                  {step}
                </span>
                {index < t.stepStrip.length - 1 ? (
                  <span className="hidden size-1.5 bg-brand-mint sm:block" aria-hidden="true" />
                ) : null}
              </li>
            ))}
          </ol>
          <DarkWindow
            label={zhLang ? '发布演示切换' : 'Release demo tabs'}
            tabs={[
              { id: 'artifacts', label: t.demoTabs.artifacts, hash: 'artifacts', content: artifactPreview },
              {
                id: 'config',
                label: t.demoTabs.config,
                hash: 'publishers',
                code: publishersYaml(zhLang),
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

      {/* Next steps */}
      <section className="bg-background">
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
