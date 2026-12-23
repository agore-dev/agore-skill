'use client';

import { useRef } from 'react';
import Link from 'next/link';
import { motion, useInView } from 'motion/react';
import { useReducedMotionSetting } from '@/components/motion/use-reduced-motion';
import {
  PackagePlus,
  ScanSearch,
  ShieldCheck,
  Tag,
  Workflow,
} from 'lucide-react';

/**
 * LifecycleFlow renders the five pipeline commands on an exact SVG track
 * between the outer icon centers. A single beam packet crosses the track as
 * nodes light up in sequence. Reduced-motion visitors receive the completed diagram.
 */
const stages = [
  {
    name: 'init',
    href: '/docs/reference/cli#init',
    Icon: Workflow,
    caption: ['config & CI', '生成配置与 CI'],
  },
  {
    name: 'create',
    href: '/docs/reference/cli#create',
    Icon: PackagePlus,
    caption: ['scaffold a Skill', '生成 Skill 骨架'],
  },
  {
    name: 'inspect',
    href: '/docs/reference/cli#inspect',
    Icon: ScanSearch,
    caption: ['quantify context cost', '量化上下文成本'],
  },
  {
    name: 'lint',
    href: '/docs/reference/cli#lint',
    Icon: ShieldCheck,
    caption: ['ten-rule gate', '十条规则把关'],
  },
  {
    name: 'release',
    href: '/docs/reference/cli#release',
    Icon: Tag,
    caption: ['bundle & publish', '打包归档发布'],
  },
];

export function LifecycleFlow({ lang }: { lang: string }) {
  const zh = lang === 'zh' ? 1 : 0;
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref, { once: true, amount: 0.3 });
  const reduceMotion = useReducedMotionSetting();
  const delayFor = (index: number) => (reduceMotion ? 0 : 0.12 + index * 0.16);
  const duration = (value: number) => (reduceMotion ? 0 : value);
  const ease: [number, number, number, number] = [0.22, 1, 0.36, 1];

  return (
    <div ref={ref} className="agore-lifecycle">
      <style>{`
        @media (prefers-reduced-motion: reduce) {
          .agore-lifecycle .lifecycle-node { opacity: 1 !important; transform: none !important; }
          .agore-lifecycle .lifecycle-beam,
          .agore-lifecycle .lifecycle-beam-mobile { transform: none !important; }
        }
      `}</style>
      <div className="relative mx-auto max-w-3xl px-2 py-8 md:px-8 md:py-10">
        {/* Mobile connector: a vertical hairline through the icon column. */}
        <div
          aria-hidden
          className="absolute top-[54px] bottom-[54px] left-[calc(0.5rem+22px)] w-px -translate-x-1/2 overflow-hidden bg-foreground/20 md:hidden"
        >
          <motion.div
            className="lifecycle-beam-mobile h-full w-full origin-top bg-primary/60"
            initial={{ scaleY: 0 }}
            animate={{ scaleY: inView ? 1 : 0 }}
            transition={{ duration: duration(1.15), ease, delay: reduceMotion ? 0 : 0.05 }}
          />
        </div>

        <div className="relative">
          <div aria-hidden className="absolute top-[22px] right-12 left-12 hidden md:block">
            <svg className="block h-px w-full overflow-visible" viewBox="0 0 1000 1" preserveAspectRatio="none">
              <line x1="0" y1="0.5" x2="1000" y2="0.5" stroke="currentColor" strokeWidth="1" vectorEffect="non-scaling-stroke" className="text-foreground/20" />
              <motion.line
                x1="0"
                y1="0.5"
                x2="1000"
                y2="0.5"
                stroke="currentColor"
                strokeWidth="2"
                vectorEffect="non-scaling-stroke"
                className="lifecycle-beam text-primary"
                initial={{ pathLength: reduceMotion ? 1 : 0 }}
                animate={{ pathLength: inView || reduceMotion ? 1 : 0 }}
                transition={{ duration: duration(1.15), ease, delay: reduceMotion ? 0 : 0.05 }}
              />
            </svg>
            {!reduceMotion ? (
              <motion.span
                className="lifecycle-packet absolute -top-[3px] left-0 size-1.5 -translate-x-1/2 bg-primary shadow-[2px_2px_0_var(--brand-periwinkle)]"
                initial={{ opacity: 0 }}
                animate={inView ? { left: ['0%', '100%'], opacity: [0, 1, 1, 0] } : { opacity: 0 }}
                transition={{ duration: 1.4, ease: 'linear', delay: 0.2 }}
              />
            ) : null}
          </div>
          <ol className="relative flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
          {stages.map((stage, index) => (
            <motion.li
              key={stage.name}
              className="lifecycle-node"
              initial={{ opacity: 0, y: 8 }}
              animate={inView ? { opacity: 1, y: 0 } : { opacity: 0, y: 8 }}
              transition={{
                duration: duration(0.36),
                ease,
                delay: delayFor(index),
              }}
            >
              <Link
                href={`/${lang}${stage.href}`}
                className="group flex w-full items-center gap-3 text-left md:w-24 md:flex-col md:items-center md:gap-2 md:text-center"
              >
                <motion.span
                  className="relative z-10 block shrink-0"
                  initial={false}
                  animate={inView && !reduceMotion ? { scale: [1, 1.07, 1] } : { scale: 1 }}
                  transition={{ duration: 0.42, ease: 'easeOut', delay: delayFor(index) }}
                >
                  <span className="flex size-11 items-center justify-center rounded-none border border-foreground/25 bg-card shadow-[3px_3px_0_var(--brand-periwinkle)] transition-[transform,border-color,color,box-shadow] duration-200 group-hover:-translate-y-0.5 group-hover:border-primary group-hover:text-primary group-hover:shadow-[5px_5px_0_var(--brand-periwinkle)] motion-reduce:transition-none motion-reduce:group-hover:translate-y-0 motion-reduce:group-hover:shadow-[3px_3px_0_var(--brand-periwinkle)]">
                    <stage.Icon className="size-4.5" />
                  </span>
                </motion.span>
                <span className="flex min-w-0 flex-col md:items-center">
                  <span className="font-mono text-sm font-medium">{stage.name}</span>
                  <span className="text-xs text-muted-foreground">
                    {stage.caption[zh]}
                  </span>
                </span>
              </Link>
            </motion.li>
          ))}
          </ol>
        </div>
      </div>
    </div>
  );
}
