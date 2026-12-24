'use client';

import { useRef } from 'react';
import { useInView } from 'motion/react';

type Row = { label: string; state: string };

/**
 * One-shot recorded terminal sequence driven by --lt-* accent variables.
 * The command, rule rows, progress bar and exit state finish in a stable
 * final frame. Motion starts only when the terminal enters the viewport;
 * reduced-motion visitors see the final frame immediately.
 */
export function AgoreLiveTerminal({ command, rows, summary, title, accent, accentInk, accentBright }: {
  command: string; rows: Row[]; summary: string; title: string; accent: string; accentInk: string; accentBright: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const inView = useInView(ref, { once: true, amount: 0.25 });

  return (
    <div
      ref={ref}
      data-play={inView ? 'true' : 'false'}
      style={{ '--lt-accent': accent, '--lt-accent-ink': accentInk, '--lt-accent-bright': accentBright } as React.CSSProperties}
      className="lt overflow-hidden border border-[#2A2F3B] bg-[#111318] text-left text-[#F5F5F0] shadow-[0_22px_50px_-42px_rgba(17,19,24,0.65)] [--ring:var(--brand-mint)]">
      <style>{`
        .lt .lt-type {
          display: inline-block;
          width: 100%;
          max-width: 100%;
          overflow: hidden;
          white-space: nowrap;
          vertical-align: bottom;
          animation: lt-type 1.05s steps(26, end) 0.15s both paused;
        }
        @keyframes lt-type { from { width: 0; } to { width: 100%; } }
        .lt .lt-caret { animation: lt-caret 0.9s steps(1) 0.15s 2 both paused; }
        @keyframes lt-caret { 50% { opacity: 0; } }
        .lt .lt-row {
          animation: lt-row 0.32s ease-out var(--lt-row-delay, 0s) both paused;
        }
        @keyframes lt-row { from { opacity: 0; transform: translateY(3px); } to { opacity: 1; transform: none; } }
        .lt .lt-fill {
          transform-origin: left;
          animation: lt-fill 0.55s ease-in-out 2.35s both paused;
        }
        @keyframes lt-fill { from { transform: scaleX(0); } to { transform: scaleX(1); } }
        .lt .lt-exit { animation: lt-exit 0.35s ease-out 2.75s both paused; }
        @keyframes lt-exit { from { opacity: 0; transform: translateY(2px); } to { opacity: 1; transform: none; } }
        .lt[data-play="true"] .lt-type,
        .lt[data-play="true"] .lt-caret,
        .lt[data-play="true"] .lt-row,
        .lt[data-play="true"] .lt-fill,
        .lt[data-play="true"] .lt-exit { animation-play-state: running; }
        @media (prefers-reduced-motion: reduce) {
          .lt .lt-type,
          .lt .lt-caret,
          .lt .lt-row,
          .lt .lt-fill,
          .lt .lt-exit { animation: none; }
        }
      `}</style>
      <div className="flex items-center gap-2 border-b border-white/10 bg-[#181B22] px-3 py-3 sm:px-4">
        <span className="size-2.5 shrink-0 bg-white/15" />
        <span className="size-2.5 shrink-0 bg-white/15" />
        <span className="size-2.5 shrink-0 bg-[var(--lt-accent)]" />
        <span className="ml-3 min-w-0 flex-1 truncate font-mono text-[13px] text-[#9BA3B0]">{title}</span>
        <span className="shrink-0 border border-[var(--lt-accent)]/45 bg-[var(--lt-accent)]/10 px-2 py-0.5 font-mono text-[13px] font-semibold text-[var(--lt-accent)]">REC</span>
      </div>
      <div className="px-3 py-4 font-mono text-[15px] leading-7 sm:px-5">
        <div className="text-[var(--lt-accent)]">
          <span className="lt-type max-w-full align-bottom">
            <span className="mr-2.5 select-none text-[#9BA3B0]">$</span> <span className="text-[#F5F5F0]/90">{command}</span><span className="lt-caret">▌</span>
          </span>
        </div>
        <div className="mt-3 space-y-1.5">
          {rows.map((row, i) => (
            <div
              key={row.label}
              className="lt-row flex items-baseline gap-2"
              style={{ '--lt-row-delay': `${1.15 + i * 0.28}s` } as React.CSSProperties}
            >
              <span className="text-[#9BA3B0]">{row.label}</span>
              <span className="flex-1 border-b border-dotted border-white/10" />
              <span className="text-[var(--lt-accent)]">{row.state}</span>
            </div>
          ))}
        </div>
        <div className="mt-4 h-1 overflow-hidden bg-white/10">
          <div className="lt-fill h-full bg-[var(--lt-accent)]" />
        </div>
        <div className="lt-exit mt-3 flex items-center justify-between gap-2 text-[13px]">
          <span className="min-w-0 text-[#9BA3B0]">{summary}</span>
          <span className="shrink-0 whitespace-nowrap font-semibold text-[var(--lt-accent)]">exit 0</span>
        </div>
      </div>
    </div>
  );
}
