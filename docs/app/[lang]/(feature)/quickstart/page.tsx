import Link from 'next/link';
import type { Metadata } from 'next';
import {
  ArrowRight,
  ArrowUpRight,
  FlaskConical,
} from 'lucide-react';
import { Tabs, Tab } from 'fumadocs-ui/components/tabs';
import { VhsDemo } from '@/components/vhs-demo';
import { Terminal, TerminalLine } from '@/components/terminal';
import { CommandTabs } from '@/components/command-tabs';
import { CopyCommand } from '@/components/copy-command';
import { FileTree, FileTreeFile, FileTreeFolder } from '@/components/file-tree';
import { SiteFooter } from '@/components/agore/site-footer';
import { installCommand } from '@/lib/shared';
import { cn } from '@/lib/utils';

type Copy = {
  badge: string;
  heroTitle: React.ReactNode;
  heroText: string;
  installEyebrow: string;
  installHeading: React.ReactNode;
  installText: string;
  verifyLabel: string;
  scenarioEyebrow: string;
  scenarioHeading: React.ReactNode;
  scenarioText: string;
  tabNew: string;
  tabExisting: string;
  templatesHeading: string;
  templates: { name: string; isDefault?: boolean; files: string; usecase: string }[];
  flowHeading: string;
  flow: { title: string; text: string; command?: string; demo?: string; demoAlt?: string }[];
  treeTitle: string;
  existing: {
    initTitle: string;
    initText: string;
    initPoints: string[];
    discoveryTitle: string;
    discoveryText: string;
    pathsYaml: string;
    targetTitle: string;
    targetText: string;
    changedTitle: string;
    changedText: string;
  };
  evalEyebrow: string;
  evalHeading: React.ReactNode;
  evalText: string;
  evalInstall: string;
  evalLink: string;
  evalLinkLabel: string;
  nextTitle: string;
  nextSteps: { title: string; text: string; href: string }[];
};

const zh: Copy = {
  badge: 'Quickstart · 五分钟上手',
  heroTitle: (
    <>
      五分钟，跑通你的
      <br />
      第一个<span className="text-brand-mint-ink dark:text-brand-mint">可发布 Skill</span>。
    </>
  ),
  heroText:
    '单二进制安装，支持从零脚手架新建或零配置接入已有 Monorepo，一气呵成完成检查与快照发布。',
  installEyebrow: '01 · 安装 CLI',
  installHeading: '一条命令装好，离线即可运行',
  installText:
    'agore-skill 是单个静态二进制文件，除 git 外无其他运行时依赖。日常使用推荐 Homebrew，参与开发可以从源码构建。',
  verifyLabel: '验证安装',
  scenarioEyebrow: '02 · 两种起点',
  scenarioHeading: '从零新建，或接入已有仓库',
  scenarioText: '同一个 CLI 覆盖两种场景：空目录走完整六步流程，已有仓库零配置自动发现 Skill。',
  tabNew: '从零新建',
  tabExisting: '接入已有仓库 / Monorepo',
  templatesHeading: '三套内置模板，开箱通过全部十条规则',
  templates: [
    { name: 'minimal', files: 'SKILL.md', usecase: '规则简短，一屏内就能讲清，不需要额外参考文档。' },
    { name: 'progressive', isDefault: true, files: 'SKILL.md · references/guide.md', usecase: '入口保持精简，详细手册与示例下沉到 references/ 按需加载。' },
    { name: 'scripted', files: 'SKILL.md · references/guide.md · scripts/run.sh', usecase: '除说明文档外，还需要随 Skill 分发可执行脚本（自带 shebang 与 0755 权限）。' },
  ],
  flowHeading: '六步跑通完整流程',
  flow: [
    { title: '创建空 Git 仓库', text: 'inspect --changed 与 release 会读取 Git 状态，先初始化为 Git 仓库。', command: 'mkdir demo-repo && cd demo-repo && git init -b main' },
    { title: '初始化工作区', text: '自动探测并写入 agore.yaml、.gitignore 与 CI 工作流。', command: 'agore-skill init --yes', demo: 'workflow-init', demoAlt: '终端录屏：agore-skill init --yes 在空仓库中运行，打印绿色的 Created agore.yaml，并生成 .gitignore 与 CI 工作流。' },
    { title: '生成第一个 Skill', text: '内置 progressive 模板生成 SKILL.md 与 references/guide.md。', command: 'agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."', demo: 'workflow-create', demoAlt: '终端录屏：agore-skill create 生成 skills/demo-skill，打印绿色的 Created 行与文件列表。' },
    { title: '查看上下文预算', text: '面板按 L1 / L2 / L3 拆解上下文成本，版本徽章来自 Git Tag。', command: 'agore-skill inspect', demo: 'workflow-inspect', demoAlt: '终端录屏：agore-skill inspect 渲染带进度条的预算面板与 L3 渐进式披露树。' },
    { title: '执行严格 Lint 检查', text: '--strict 模式下任何 Warning 都会以退出码 1 失败。', command: 'agore-skill lint --strict', demo: 'workflow-lint', demoAlt: '终端录屏：agore-skill lint --strict 输出绿色的 No lint issues found。' },
    { title: '生成本地快照归档', text: '四个产物写入 dist/，不打 Tag、不碰远端，SKILL.md 原封不动。', command: 'agore-skill release --skill demo-skill --snapshot --clean', demo: 'workflow-release', demoAlt: '终端录屏：快照发布把 Skill 打包为 v0.0.0-snapshot，在 dist/ 输出 zip、tar.gz、校验和与 changelog。' },
  ],
  treeTitle: 'demo-repo',
  existing: {
    initTitle: 'agore-skill init 自动探测已有仓库',
    initText: '在仓库根目录运行 init，不干扰现有代码：',
    initPoints: [
      'project.name 取当前目录名，repository 读取 git remote get-url origin',
      'workspace.base 默认 main，主干不同可直接改',
      'skill.paths 按目录结构自动推断：根目录 SKILL.md 命中 .，只有 skills/ 时命中 skills/*',
      '已存在 agore.yaml 时安全中止，--force 才会覆盖',
    ],
    discoveryTitle: '零配置发现：没有 mode 字段',
    discoveryText:
      '不区分单仓与 Monorepo：匹配 skill.paths 的目录只要直接包含 SKILL.md 或 skill.md，就是一个 Skill。根目录 Skill 固定排在最前。',
    pathsYaml: `# agore.yaml
skill:
  paths:
    - "."
    - "skills/*"`,
    targetTitle: '精准指定目标',
    targetText:
      'inspect 与 lint 支持按名称、相对目录或 SKILL.md 路径指定一个或多个目标；多 Skill 仓库中 release 必须显式传 --skill。',
    changedTitle: '增量检查 --changed',
    changedText:
      'PR 流水线只检查本次改动：git diff base...HEAD 与 git status --porcelain 合并去重，本地未提交的修改也能立即命中。',
  },
  evalEyebrow: '03 · 下一步',
  evalHeading: '接入评测，或深入参考文档',
  evalText:
    'agore-skill 专注生产端生命周期，不包含评测逻辑。评测由独立分发的 agore-eval CLI 提供，版本完全解耦。',
  evalInstall: 'brew install agore-dev/tap/agore-eval',
  evalLink: 'https://eval.agore.dev/zh',
  evalLinkLabel: '前往 agore-eval 官方文档',
  nextTitle: '继续深入',
  nextSteps: [
    { title: 'Lint', text: '十条确定性规则、上下文预算与 SARIF 集成。', href: '/lint' },
    { title: 'Release', text: '独立 Git Tag 发布与确定性产物。', href: '/release' },
    { title: '技术参考', text: 'CLI、配置、Lint 规则、JSON 与 SARIF 结构、发布产物格式。', href: '/docs' },
  ],
};

const en: Copy = {
  badge: 'Quickstart · Five minutes',
  heroTitle: (
    <>
      Ship your first reproducible{' '}
      <br className="hidden md:block" />
      Skill in <span className="text-brand-mint-ink dark:text-brand-mint">five minutes</span>.
    </>
  ),
  heroText:
    'One static binary to install, scaffold from scratch or adopt an existing monorepo with zero config, then check and snapshot-release in one go.',
  installEyebrow: '01 · Install the CLI',
  installHeading: 'One command to install, fully offline afterwards',
  installText:
    'agore-skill is a single static binary with no runtime dependency beyond git. Homebrew is recommended for daily use; build from source to contribute.',
  verifyLabel: 'Verify the install',
  scenarioEyebrow: '02 · Two starting points',
  scenarioHeading: 'Start from scratch, or adopt an existing repository',
  scenarioText: 'The same CLI covers both: walk the full six-step flow in an empty directory, or let zero-config discovery find skills in an existing repo.',
  tabNew: 'From scratch',
  tabExisting: 'Existing repo / Monorepo',
  templatesHeading: 'Three embedded templates, lint-clean out of the box',
  templates: [
    { name: 'minimal', files: 'SKILL.md', usecase: 'Short rules that fit on one screen, no extra references needed.' },
    { name: 'progressive', isDefault: true, files: 'SKILL.md · references/guide.md', usecase: 'Keep the entry lean, push the long manual and examples into references/ for on-demand loading.' },
    { name: 'scripted', files: 'SKILL.md · references/guide.md · scripts/run.sh', usecase: 'Ship an executable script with the skill (shebang and 0755 permissions included).' },
  ],
  flowHeading: 'Six steps to a full run',
  flow: [
    { title: 'Create an empty git repository', text: 'inspect --changed and release read git state, so initialize a repository first.', command: 'mkdir demo-repo && cd demo-repo && git init -b main' },
    { title: 'Initialize the workspace', text: 'Detects the layout and writes agore.yaml, .gitignore and the CI workflow.', command: 'agore-skill init --yes', demo: 'workflow-init', demoAlt: 'Terminal recording: agore-skill init --yes writes agore.yaml, .gitignore and the CI workflow in an empty repo.' },
    { title: 'Scaffold your first skill', text: 'The embedded progressive template generates SKILL.md and references/guide.md.', command: 'agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."', demo: 'workflow-create', demoAlt: 'Terminal recording: agore-skill create scaffolds skills/demo-skill and prints the green Created line with the file list.' },
    { title: 'Inspect the context budget', text: 'The panel breaks context cost into L1 / L2 / L3; the version badge comes from git tags.', command: 'agore-skill inspect', demo: 'workflow-inspect', demoAlt: 'Terminal recording: agore-skill inspect renders the budget panel with progress bars and the L3 disclosure tree.' },
    { title: 'Run the strict lint gate', text: 'Under --strict any warning fails with exit code 1.', command: 'agore-skill lint --strict', demo: 'workflow-lint', demoAlt: 'Terminal recording: agore-skill lint --strict prints the green No lint issues found line.' },
    { title: 'Build a local snapshot', text: 'Four artifacts land in dist/ — no tag, no remote upload, SKILL.md untouched.', command: 'agore-skill release --skill demo-skill --snapshot --clean', demo: 'workflow-release', demoAlt: 'Terminal recording: the snapshot release bundles the skill as v0.0.0-snapshot into dist/ with zip, tar.gz, checksums and changelog.' },
  ],
  treeTitle: 'demo-repo',
  existing: {
    initTitle: 'agore-skill init detects existing repositories',
    initText: 'Run init at the repository root without disturbing existing code:',
    initPoints: [
      'project.name takes the current directory name; repository reads git remote get-url origin',
      'workspace.base defaults to main; change it directly if your trunk differs',
      'skill.paths is inferred from the layout: a root SKILL.md hits ., only skills/ hits skills/*',
      'An existing agore.yaml aborts safely; --force is required to overwrite',
    ],
    discoveryTitle: 'Zero-config discovery: no mode field',
    discoveryText:
      'Single-repo and monorepo are not different modes: any directory matching skill.paths that directly contains SKILL.md or skill.md is a skill. The root skill always sorts first.',
    pathsYaml: `# agore.yaml
skill:
  paths:
    - "."
    - "skills/*"`,
    targetTitle: 'Target precisely',
    targetText:
      'inspect and lint accept one or more targets by name, relative directory or SKILL.md path; in multi-skill workspaces release requires an explicit --skill.',
    changedTitle: 'Incremental checks with --changed',
    changedText:
      'PR pipelines check only what changed: git diff base...HEAD merged with git status --porcelain, so even uncommitted local edits match immediately.',
  },
  evalEyebrow: '03 · Next steps',
  evalHeading: 'Wire up evaluation, or dive into the reference',
  evalText:
    'agore-skill focuses on the production lifecycle and ships no evaluation logic. Evaluation lives in the separately distributed agore-eval CLI, fully version-decoupled.',
  evalInstall: 'brew install agore-dev/tap/agore-eval',
  evalLink: 'https://eval.agore.dev/en',
  evalLinkLabel: 'Visit the agore-eval docs',
  nextTitle: 'Go deeper',
  nextSteps: [
    { title: 'Lint', text: 'Ten deterministic rules, context budgets and SARIF integration.', href: '/lint' },
    { title: 'Release', text: 'Independent git-tag releases with deterministic artifacts.', href: '/release' },
    { title: 'Reference', text: 'CLI, config, lint rules, JSON & SARIF schemas, and the release format.', href: '/docs' },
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
    title: zhLang ? '快速开始 · 五分钟跑通第一个 Skill' : 'Quickstart — your first Skill in five minutes',
    description: zhLang
      ? '单二进制安装，支持从零脚手架新建或零配置接入已有 Monorepo，一气呵成完成检查与快照发布。'
      : 'Install one static binary, scaffold from scratch or adopt an existing monorepo, then check and snapshot-release in one go.',
    alternates: {
      canonical: `/${lang}/quickstart`,
      languages: { en: '/en/quickstart', zh: '/zh/quickstart', 'x-default': '/en/quickstart' },
    },
  };
}

export default async function QuickstartPage(props: { params: Promise<{ lang: string }> }) {
  const { lang } = await props.params;
  const t = lang === 'zh' ? zh : en;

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

      {/* 01 · Install */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.installEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.installHeading}</h2>
            <p className="lede">{t.installText}</p>
          </div>
          <CommandTabs
            items={lang === 'zh' ? ['Homebrew（推荐）', '源码构建（贡献者）'] : ['Homebrew (recommended)', 'Build from source (contributors)']}
          >
            <Tab>
              <Terminal
                dark
                title="Homebrew"
                className="my-4 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              >
                <TerminalLine type="command">brew install agore-dev/tap/agore-skill</TerminalLine>
              </Terminal>
              <p className="text-[15px] leading-relaxed text-muted-foreground">
                {lang === 'zh'
                  ? 'Homebrew 从 agore-dev/homebrew-tap 下载对应平台的发布二进制并放入 PATH。后续可用 brew upgrade agore-skill 升级。'
                  : 'Homebrew downloads the platform release binary from agore-dev/homebrew-tap and puts it on PATH. Upgrade later with brew upgrade agore-skill.'}
              </p>
            </Tab>
            <Tab>
              <Terminal
                dark
                title={lang === 'zh' ? '从源码构建' : 'Build from source'}
                className="my-4 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
              >
                <TerminalLine type="command">git clone https://github.com/agore-dev/agore-skill.git</TerminalLine>
                <TerminalLine type="command">cd agore-skill</TerminalLine>
                <TerminalLine type="command">mise install</TerminalLine>
                <TerminalLine type="command">mise run build</TerminalLine>
                <TerminalLine type="command">export PATH="$PWD/bin:$PATH"</TerminalLine>
              </Terminal>
              <p className="text-[15px] leading-relaxed text-muted-foreground">
                {lang === 'zh'
                  ? 'mise run build 使用仓库 mise.toml 锁定的工具链生成 bin/agore-skill。没有 mise 时，Go 1.26.0+ 运行 go build -o bin/agore-skill ./cmd/agore-skill 同样有效。'
                  : 'mise run build compiles bin/agore-skill with the toolchain pinned in mise.toml. Without mise, Go 1.26.0+ can run go build -o bin/agore-skill ./cmd/agore-skill directly.'}
              </p>
            </Tab>
          </CommandTabs>
          <p className="mb-3 mt-8 text-[15px] font-semibold">{t.verifyLabel}</p>
          <CopyCommand command={`agore-skill --version`} dark className="max-w-xl" />
        </div>
      </section>

      {/* 02 · Scenarios */}
      <section className="border-y border-border bg-secondary/35">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.scenarioEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.scenarioHeading}</h2>
            <p className="lede">{t.scenarioText}</p>
          </div>
          <Tabs
            items={[t.tabNew, t.tabExisting]}
            className="my-0 rounded-lg border bg-card"
          >
            {/* Tab 1 · from scratch */}
            <Tab>
              <h3 className="h3-display mb-6 mt-2">{t.templatesHeading}</h3>
              <div className="grid gap-4 md:grid-cols-3">
                {t.templates.map((template) => (
                  <div
                    key={template.name}
                    className={cn(
                      'brand-panel flex flex-col gap-3 p-6',
                      template.isDefault && 'border-l-2 border-l-brand-mint',
                    )}
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-[15px] font-semibold">{template.name}</span>
                      {template.isDefault ? (
                        <span className="border border-[#0A6B4A]/30 bg-brand-mint-soft px-1.5 py-0.5 font-mono text-[13px] leading-none text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                          {lang === 'zh' ? '默认' : 'default'}
                        </span>
                      ) : null}
                    </div>
                    <p className="font-mono text-[13px] leading-relaxed text-muted-foreground">{template.files}</p>
                    <p className="text-[15px] leading-relaxed text-muted-foreground">{template.usecase}</p>
                  </div>
                ))}
              </div>

              <h3 className="h3-display mb-6 mt-12">{t.flowHeading}</h3>
              <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
                <div className="flex flex-col gap-3">
                  {t.flow.map((step, index) => (
                    <div key={step.title} className="brand-panel flex gap-4 p-5">
                      <span className="flex size-8 shrink-0 items-center justify-center border border-[#0A6B4A]/20 bg-brand-mint-soft font-mono text-[13px] font-semibold text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                        {index + 1}
                      </span>
                      <div className="min-w-0">
                        <h4 className="text-[15px] font-semibold">{step.title}</h4>
                        <p className="mt-1 text-[15px] leading-relaxed text-muted-foreground">{step.text}</p>
                        {step.command ? (
                          <code className="mt-2 block border border-border bg-muted/50 px-2 py-1.5 font-mono text-[13px] leading-relaxed text-foreground/85 [overflow-wrap:anywhere]">
                            {step.command}
                          </code>
                        ) : null}
                      </div>
                    </div>
                  ))}
                </div>
                <div className="flex flex-col gap-6">
                  <FileTree title={t.treeTitle}>
                    <FileTreeFile name="agore.yaml" note={lang === 'zh' ? '工作区配置' : 'workspace config'} />
                    <FileTreeFile name=".gitignore" note="init" />
                    <FileTreeFolder name=".github/workflows">
                      <FileTreeFile name="agore-skill.yml" note={lang === 'zh' ? 'CI 工作流' : 'CI workflow'} />
                    </FileTreeFolder>
                    <FileTreeFolder name="skills/demo-skill">
                      <FileTreeFile name="SKILL.md" note={lang === 'zh' ? '入口文件' : 'entrypoint'} />
                      <FileTreeFolder name="references">
                        <FileTreeFile name="guide.md" note="108 tokens" />
                      </FileTreeFolder>
                    </FileTreeFolder>
                    <FileTreeFolder name="dist">
                      <FileTreeFile name="demo-skill_v0.0.0-snapshot.zip" />
                      <FileTreeFile name="demo-skill_v0.0.0-snapshot.tar.gz" />
                      <FileTreeFile name="demo-skill_v0.0.0-snapshot_checksums.txt" />
                      <FileTreeFile name="demo-skill_v0.0.0-snapshot_CHANGELOG.md" />
                    </FileTreeFolder>
                  </FileTree>
                  {t.flow
                    .filter((step) => step.demo)
                    .map((step) => (
                      <VhsDemo
                        key={step.demo}
                        name={step.demo as string}
                        caption={step.title}
                        alt={step.demoAlt ?? step.title}
                        className="mb-0 shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
                      />
                    ))}
                </div>
              </div>
            </Tab>

            {/* Tab 2 · existing repo */}
            <Tab>
              <div className="grid gap-4 lg:grid-cols-2">
                <div className="brand-panel flex flex-col gap-3 p-6">
                  <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{t.existing.initTitle}</h3>
                  <p className="text-[15px] leading-relaxed text-muted-foreground">{t.existing.initText}</p>
                  <Terminal dark title="agore-skill init --yes" className="my-2">
                    <TerminalLine type="command">agore-skill init --yes</TerminalLine>
                    <TerminalLine type="output" tone="success">✓ Created /path/to/repo/agore.yaml</TerminalLine>
                  </Terminal>
                  <ul className="flex flex-col gap-2">
                    {t.existing.initPoints.map((point) => (
                      <li key={point} className="flex items-start gap-2 text-[15px] leading-relaxed text-muted-foreground">
                        <span className="mt-2 size-1.5 shrink-0 bg-brand-mint" aria-hidden="true" />
                        {point}
                      </li>
                    ))}
                  </ul>
                </div>
                <div className="flex flex-col gap-4">
                  <div className="brand-panel flex flex-col gap-3 p-6">
                    <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{t.existing.discoveryTitle}</h3>
                    <p className="text-[15px] leading-relaxed text-muted-foreground">{t.existing.discoveryText}</p>
                    <FileTree title="repo">
                      <FileTreeFile name="SKILL.md" note={lang === 'zh' ? '根目录 Skill' : 'root skill'} />
                      <FileTreeFolder name="skills">
                        <FileTreeFolder name="alpha">
                          <FileTreeFile name="SKILL.md" />
                        </FileTreeFolder>
                        <FileTreeFolder name="beta">
                          <FileTreeFile name="SKILL.md" />
                        </FileTreeFolder>
                      </FileTreeFolder>
                    </FileTree>
                    <pre className="border border-border bg-muted/50 px-3 py-2 font-mono text-[13px] leading-relaxed text-foreground/85">
                      {t.existing.pathsYaml}
                    </pre>
                  </div>
                  <div className="brand-panel flex flex-col gap-3 p-6">
                    <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{t.existing.targetTitle}</h3>
                    <p className="text-[15px] leading-relaxed text-muted-foreground">{t.existing.targetText}</p>
                    <Terminal dark title={`agore-skill inspect alpha`} className="my-2">
                      <TerminalLine type="command">agore-skill inspect alpha</TerminalLine>
                      <TerminalLine type="command">agore-skill lint --strict --changed</TerminalLine>
                    </Terminal>
                  </div>
                  <div className="brand-panel flex flex-col gap-3 p-6">
                    <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">{t.existing.changedTitle}</h3>
                    <p className="text-[15px] leading-relaxed text-muted-foreground">{t.existing.changedText}</p>
                  </div>
                </div>
              </div>
            </Tab>
          </Tabs>
        </div>
      </section>

      {/* 03 · Eval + next steps */}
      <section className="bg-background">
        <div className="mx-auto w-full max-w-6xl px-6 py-16 md:py-20">
          <div className="mb-10 flex flex-col gap-3">
            <Eyebrow>{t.evalEyebrow}</Eyebrow>
            <h2 className="h2-display">{t.evalHeading}</h2>
          </div>
          <div className="brand-panel mb-10 flex flex-col gap-4 border-l-2 border-l-brand-mint p-6 md:flex-row md:items-center md:justify-between">
            <div className="flex items-start gap-4">
              <span className="flex size-11 shrink-0 items-center justify-center border border-[#0A6B4A]/20 bg-brand-mint-soft text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]">
                <FlaskConical className="size-4.5" aria-hidden="true" />
              </span>
              <div>
                <h3 className="font-display text-[1.25rem] font-semibold tracking-[-0.015em]">Agore Eval</h3>
                <p className="mt-1 max-w-xl text-[15px] leading-relaxed text-muted-foreground">{t.evalText}</p>
                <CopyCommand command={t.evalInstall} className="mt-4 max-w-md" />
              </div>
            </div>
            <a
              href={t.evalLink}
              target="_blank"
              rel="noreferrer"
              className="inline-flex h-11 shrink-0 items-center gap-2 border border-[#0A6B4A]/20 bg-brand-mint px-6 text-[15px] font-semibold text-[#07241A] shadow-[0_1px_2px_rgba(17,19,24,0.08)] transition-colors hover:bg-[#57d6a8] motion-safe:active:translate-y-px"
            >
              {t.evalLinkLabel}
              <ArrowUpRight className="size-4" aria-hidden="true" />
            </a>
          </div>
          <h3 className="h3-display mb-6">{t.nextTitle}</h3>
          <div className="grid gap-4 md:grid-cols-3">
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
