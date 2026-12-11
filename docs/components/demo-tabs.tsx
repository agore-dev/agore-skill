'use client';

import { useEffect, useRef, useState } from 'react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { VhsDemo } from '@/components/vhs-demo';
import { cn } from '@/lib/utils';

/**
 * DemoTabs rotates through one terminal recording per command. A horizontal
 * tab strip sits on top; below it the command name and a one-line summary
 * on the left change together with the recording on the right. Each tab
 * stays on screen exactly as long as its recording runs, then advances to
 * the next one. All recordings are VHS renders from docs/vhs/, never
 * mocked. Durations were measured from the GIF frame delays.
 */
const demos = [
  {
    id: 'init',
    name: 'workflow-init',
    duration: 1600,
    alt: [
      'Terminal recording of agore-skill init --yes in an empty repository: it prints a green Created agore.yaml line and generates .gitignore and the CI workflow.',
      '终端录屏：agore-skill init --yes 在空仓库中运行，打印一行绿色的 Created agore.yaml，并顺带生成 .gitignore 与 CI 工作流。',
    ],
    caption: [
      'Generates agore.yaml and the CI workflow in the current repository.',
      '在当前仓库生成 agore.yaml 与 CI 工作流。',
    ],
  },
  {
    id: 'create',
    name: 'create',
    duration: 9640,
    alt: [
      'Terminal recording of agore-skill create: the huh form opens with Skill Name, What does this skill do?, When should the agent trigger this skill? and a Template select. The operator types demo-skill, a description and a trigger, nudges the template highlight and submits; the CLI answers with a green Created skills/demo-skill (progressive) line and the scaffolded file list.',
      '终端录屏：agore-skill create 打开交互式表单，依次填写名称、描述、触发条件并选择模板，提交后打印绿色的 Created 行与脚手架文件列表。',
    ],
    caption: [
      'Asks for name, description and trigger, then scaffolds a Skill from one of three templates.',
      '交互式填写名称、描述与触发条件，从三套模板生成 Skill 骨架。',
    ],
  },
  {
    id: 'inspect',
    name: 'workflow-inspect',
    duration: 2040,
    alt: [
      'Terminal recording of agore-skill inspect: a budget panel with progress bars and the progressive disclosure tree.',
      '终端录屏：agore-skill inspect 渲染预算面板，包含进度条与渐进式披露树。',
    ],
    caption: [
      'Reports the L1/L2/L3 token usage and dead references of a Skill.',
      '报告 Skill 的 L1/L2/L3 Token 占用与失效引用。',
    ],
  },
  {
    id: 'lint',
    name: 'workflow-lint',
    duration: 1680,
    alt: [
      'Terminal recording of agore-skill lint --strict printing a green No lint issues found line.',
      '终端录屏：agore-skill lint --strict 运行并打印一行绿色的 No lint issues found。',
    ],
    caption: [
      'Runs ten static checks against every Skill and reports pass or fail.',
      '对每个 Skill 执行十条静态检查，输出通过或失败。',
    ],
  },
  {
    id: 'release',
    name: 'workflow-release',
    duration: 4320,
    alt: [
      'Terminal recording of agore-skill release in snapshot mode: the skill is bundled into dist/ as zip, tar.gz, checksums and changelog files.',
      '终端录屏：agore-skill release 以快照模式把 Skill 打包进 dist/，生成 zip、tar.gz、校验和与变更日志。',
    ],
    caption: [
      'Packages a Skill under its Git tag into archives, checksums and a changelog.',
      '按 Git Tag 打包 Skill，生成归档、校验和与变更日志。',
    ],
  },
];

export function DemoTabs() {
  const { locale } = useI18n();
  const zh = locale === 'zh' ? 1 : 0;
  const [active, setActive] = useState(0);
  const deadlineRef = useRef(Date.now() + demos[0].duration);

  useEffect(() => {
    const delay = Math.max(500, deadlineRef.current - Date.now());
    const timer = setTimeout(() => {
      const next = (active + 1) % demos.length;
      deadlineRef.current = Date.now() + demos[next].duration;
      setActive(next);
    }, delay);
    return () => clearTimeout(timer);
  }, [active]);

  const select = (index: number) => {
    deadlineRef.current = Date.now() + demos[index].duration;
    setActive(index);
  };

  const demo = demos[active];

  return (
    <div>
      <div
        role="tablist"
        aria-label={zh ? '按命令查看演示' : 'Demos by command'}
        className="mb-8 flex flex-wrap justify-center gap-1 rounded-xl border bg-muted/40 p-1"
      >
        {demos.map((item, index) => (
          <button
            key={item.id}
            role="tab"
            aria-selected={index === active}
            onClick={() => select(index)}
            className={cn(
              'rounded-lg px-4 py-1.5 font-mono text-sm transition-colors',
              index === active
                ? 'bg-background text-foreground shadow-sm'
                : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {item.id}
          </button>
        ))}
      </div>
      <div
        key={demo.id}
        className="grid animate-[demo-fade_0.4s_ease-out] gap-8 md:grid-cols-[minmax(0,240px)_minmax(0,1fr)] md:items-center"
      >
        <style>{`
          @keyframes demo-fade {
            from { opacity: 0; transform: translateY(4px); }
            to { opacity: 1; transform: none; }
          }
        `}</style>
        <div>
          <h3 className="font-mono text-2xl font-semibold tracking-tight">
            {demo.id}
          </h3>
          <p className="mt-3 text-sm leading-relaxed text-muted-foreground">
            {demo.caption[zh]}
          </p>
        </div>
        <VhsDemo name={demo.name} alt={demo.alt[zh]} className="my-0" />
      </div>
    </div>
  );
}
