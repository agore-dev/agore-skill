import Link from 'next/link';
import {
  PackagePlus,
  ScanSearch,
  ShieldCheck,
  Tag,
  Workflow,
} from 'lucide-react';

/**
 * LifecycleFlow renders the five pipeline commands as a hairline connector
 * with an animated dash flow, replacing a card grid. Pure SVG + CSS, no JS.
 */
const stages = [
  {
    name: 'init',
    href: '/docs/user/reference/init',
    Icon: Workflow,
    caption: ['config & CI', '写好配置与 CI'],
  },
  {
    name: 'create',
    href: '/docs/user/reference/create',
    Icon: PackagePlus,
    caption: ['scaffold a Skill', '生成 Skill 骨架'],
  },
  {
    name: 'inspect',
    href: '/docs/user/reference/inspect',
    Icon: ScanSearch,
    caption: ['quantify context cost', '量化上下文成本'],
  },
  {
    name: 'lint',
    href: '/docs/user/reference/lint',
    Icon: ShieldCheck,
    caption: ['ten-rule gate', '十条规则把关'],
  },
  {
    name: 'release',
    href: '/docs/user/reference/release',
    Icon: Tag,
    caption: ['bundle & publish', '打包归档发布'],
  },
];

export function LifecycleFlow({ lang }: { lang: string }) {
  const zh = lang === 'zh' ? 1 : 0;

  return (
    <div className="overflow-x-auto">
      <style>{`
        @keyframes lifecycle-dash {
          to { stroke-dashoffset: -14; }
        }
      `}</style>
      <div className="relative mx-auto min-w-[640px] max-w-3xl px-8 py-10">
        {/* Connector: base hairline + animated flow dashes */}
        <svg
          aria-hidden
          className="absolute inset-x-8 top-[62px] h-px w-[calc(100%-4rem)]"
          preserveAspectRatio="none"
          viewBox="0 0 100 1"
        >
          <line
            x1="0"
            y1="0.5"
            x2="100"
            y2="0.5"
            stroke="currentColor"
            strokeWidth="1"
            vectorEffect="non-scaling-stroke"
            className="text-border"
          />
          <line
            x1="0"
            y1="0.5"
            x2="100"
            y2="0.5"
            stroke="currentColor"
            strokeWidth="1"
            vectorEffect="non-scaling-stroke"
            strokeDasharray="4 10"
            className="text-primary/60 [animation:lifecycle-dash_1.2s_linear_infinite]"
          />
        </svg>

        <ol className="relative flex items-start justify-between">
          {stages.map((stage) => (
            <li key={stage.name}>
              <Link
                href={`/${lang}${stage.href}`}
                className="group flex w-24 flex-col items-center gap-2 text-center"
              >
                <span className="flex size-11 items-center justify-center rounded-full border bg-card transition-colors group-hover:border-primary/50 group-hover:text-primary">
                  <stage.Icon className="size-4.5" />
                </span>
                <span className="font-mono text-sm font-medium">{stage.name}</span>
                <span className="text-xs text-muted-foreground">
                  {stage.caption[zh]}
                </span>
              </Link>
            </li>
          ))}
        </ol>
      </div>
    </div>
  );
}
