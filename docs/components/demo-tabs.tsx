'use client';

import { useEffect, useRef, useState } from 'react';
import { motion, useInView, useMotionValue } from 'motion/react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { PackagePlus, Pause, Play, ScanSearch, ShieldCheck, Tag, Workflow } from 'lucide-react';
import { VhsDemo } from '@/components/vhs-demo';
import { useReducedMotionSetting } from '@/components/motion/use-reduced-motion';
import { cn } from '@/lib/utils';
import demoDurations from '@/lib/demo-durations.json';

/**
 * DemoTabs rotates through one terminal recording per command. A horizontal
 * tab strip, progress bar and rotation toggle sit on top; below it the full
 * tabpanel stack changes together with the recording in a fixed-size frame.
 * Each tab stays on screen exactly as long as its recording runs, pauses on
 * hover or keyboard focus, and can be paused persistently. Timing pauses
 * while the section is offscreen and starts only when the section is visible.
 * All recordings are VHS renders from docs/vhs/, never mocked. Durations are
 * generated from the real GIF frame metadata.
 */
const demos = [
  {
    id: 'init',
    name: 'workflow-init',
    Icon: Workflow,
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
    Icon: PackagePlus,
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
    Icon: ScanSearch,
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
    Icon: ShieldCheck,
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
    Icon: Tag,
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
  const zh = locale === 'zh';
  const zhIndex = zh ? 1 : 0;
  const [active, setActive] = useState(0);
  const [leaving, setLeaving] = useState<number | null>(null);
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [rotationEnabled, setRotationEnabled] = useState<boolean | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const tabRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const inView = useInView(rootRef, { amount: 0.25 });
  const reduceMotion = useReducedMotionSetting();
  const progress = useMotionValue(0);
  const autoRotate = rotationEnabled ?? !reduceMotion;
  /* Default autoplay pauses on hover/focus; an explicit Play request overrides it. */
  const interactionPaused = rotationEnabled !== true && (hovered || focused);

  useEffect(() => {
    progress.set(0);
  }, [active, progress]);

  useEffect(() => {
    if (leaving === null) return;
    const timer = window.setTimeout(() => setLeaving(null), reduceMotion ? 0 : 320);
    return () => window.clearTimeout(timer);
  }, [leaving, reduceMotion]);

  useEffect(() => {
    if (!autoRotate || !inView || interactionPaused) return;
    let frame = 0;
    let last = performance.now();
    const tick = (now: number) => {
      /* Clamp large gaps so background-tab throttling pauses instead of jumps. */
      const elapsed = Math.min(now - last, 100);
      last = now;
      const duration = demoDurations[demos[active].name as keyof typeof demoDurations];
      const next = progress.get() + elapsed / duration;
      if (next >= 1) {
        progress.set(0);
        const nextIndex = (active + 1) % demos.length;
        setLeaving(active);
        setActive(nextIndex);
        return;
      }
      progress.set(next);
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [active, autoRotate, interactionPaused, inView, progress]);

  const select = (index: number) => {
    progress.set(0);
    if (index !== active) {
      setLeaving(active);
      setActive(index);
    }
  };

  const handleTabKeyDown = (event: React.KeyboardEvent<HTMLButtonElement>, index: number) => {
    let next: number | null = null;
    if (event.key === 'ArrowRight') next = (index + 1) % demos.length;
    else if (event.key === 'ArrowLeft') next = (index - 1 + demos.length) % demos.length;
    else if (event.key === 'Home') next = 0;
    else if (event.key === 'End') next = demos.length - 1;
    if (next === null) return;
    event.preventDefault();
    select(next);
    tabRefs.current[next]?.focus();
  };

  const showProgress = reduceMotion ? rotationEnabled === true : true;
  const rotationLabel = autoRotate
    ? (zh ? '暂停轮播' : 'Pause rotation')
    : (zh ? '播放轮播' : 'Play rotation');

  return (
    <div
      ref={rootRef}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => setFocused(true)}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setFocused(false);
      }}
    >
      <div className="mb-8">
        <div
          role="tablist"
          aria-label={zh ? '按命令查看演示' : 'Demos by command'}
          className="flex flex-wrap justify-center gap-1 border-b border-border pb-2"
        >
          {demos.map((item, index) => {
            const selected = index === active;
            return (
              <button
                key={item.id}
                ref={(node) => {
                  tabRefs.current[index] = node;
                }}
                id={`agore-demo-tab-${item.id}`}
                type="button"
                role="tab"
                aria-selected={selected}
                aria-controls={`agore-demo-panel-${item.id}`}
                tabIndex={selected ? 0 : -1}
                onClick={() => select(index)}
                onKeyDown={(event) => handleTabKeyDown(event, index)}
                className={cn(
                  'inline-flex items-center gap-1.5 rounded-none border px-4 py-1.5 font-mono text-[15px] transition-[color,background-color,border-color,transform,box-shadow] duration-200 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring motion-reduce:transition-none motion-safe:active:translate-y-0',
                  selected
                    ? 'border-primary bg-primary text-primary-foreground shadow-[0_1px_2px_rgba(17,19,24,0.08)] motion-safe:hover:-translate-y-0.5'
                    : 'border-transparent text-muted-foreground hover:border-foreground/15 hover:text-foreground motion-safe:hover:-translate-y-px',
                )}
              >
                <item.Icon className="size-3.5" aria-hidden="true" />
                <span>{item.id}</span>
              </button>
            );
          })}
        </div>
        <div className="mt-2 flex items-center gap-3">
          <div
            className={cn(
              'h-1 min-w-0 flex-1 overflow-hidden bg-muted',
              rotationEnabled === true ? 'block' : 'motion-reduce:hidden',
              showProgress ? undefined : 'hidden',
            )}
            aria-hidden
          >
            <motion.div
              className="h-full w-full origin-left bg-primary"
              style={{ scaleX: progress }}
            />
          </div>
          <button
            type="button"
            onClick={() => setRotationEnabled(!autoRotate)}
            aria-label={rotationLabel}
            className="inline-flex shrink-0 items-center gap-1.5 rounded-none border border-foreground/25 bg-card px-2.5 py-1 font-mono text-[13px] font-medium text-foreground/85 transition-colors hover:border-primary hover:text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring motion-reduce:transition-none"
          >
            {autoRotate ? <Pause className="size-3.5" aria-hidden="true" /> : <Play className="size-3.5" aria-hidden="true" />}
            <span>{rotationLabel}</span>
          </button>
        </div>
      </div>
      <div className="grid">
        {demos.map((item, index) => {
          const selected = index === active;
          const showMedia = selected || index === leaving;
          return (
            <div
              key={item.id}
              role="tabpanel"
              id={`agore-demo-panel-${item.id}`}
              aria-labelledby={`agore-demo-tab-${item.id}`}
              aria-hidden={!selected}
              tabIndex={selected ? 0 : -1}
              inert={!selected ? true : undefined}
              className={cn(
                'col-start-1 row-start-1 grid gap-8 transition-opacity duration-300 motion-reduce:transition-none md:grid-cols-[minmax(0,240px)_minmax(0,1fr)] md:items-center',
                selected ? 'opacity-100' : 'pointer-events-none opacity-0 select-none',
              )}
            >
              <div className="min-h-[7.5rem]">
                <h3 className="font-mono text-2xl font-semibold tracking-tight">
                  {item.id}
                </h3>
                <p className="mt-3 text-[15px] leading-relaxed text-muted-foreground">
                  {item.caption[zhIndex]}
                </p>
              </div>
              {/* Fixed-aspect stage keeps the recording frame stable across tabs. */}
              <div className="relative aspect-[1280/600] w-full">
                {showMedia ? (
                  <VhsDemo
                    name={item.name}
                    alt={item.alt[zhIndex]}
                    fill
                    className="my-0 h-full border-[#2A2F3B] shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]"
                  />
                ) : null}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
