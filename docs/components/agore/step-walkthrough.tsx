'use client';

import { useState, type ReactNode } from 'react';
import { cn } from '@/lib/utils';

export interface WalkthroughStep {
  id: string;
  /** Short human title shown on the step button. */
  title: string;
  /** Real one-line command for this step. */
  command: string;
  /** The single synced preview rendered when the step is active. */
  preview: ReactNode;
}

/**
 * StepWalkthrough pairs a clickable step list with ONE sticky preview pane.
 * Selecting a step swaps the pane's content; inactive previews stay
 * unmounted so exactly one dark focus window exists at any moment.
 */
export function StepWalkthrough({
  steps,
  label,
  defaultStep = 0,
  className,
}: {
  steps: WalkthroughStep[];
  /** Accessible name for the step list. */
  label?: string;
  /** Initially highlighted step (0-based). Defaults to the first step. */
  defaultStep?: number;
  className?: string;
}) {
  const [active, setActive] = useState(defaultStep);
  const current = steps[active];

  return (
    <div className={cn('grid gap-6 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]', className)}>
      <ol className="flex flex-col gap-3" aria-label={label}>
        {steps.map((step, index) => {
          const selected = index === active;
          return (
            <li key={step.id}>
              <button
                type="button"
                aria-pressed={selected}
                onClick={() => setActive(index)}
                className={cn(
                  'brand-panel flex w-full gap-4 p-4 text-start transition-[transform,border-color] duration-200 motion-reduce:transition-none',
                  selected
                    ? 'border-l-2 border-l-brand-mint'
                    : 'hover:-translate-y-0.5 hover:border-foreground/25 motion-reduce:hover:translate-y-0',
                )}
              >
                <span
                  className={cn(
                    'flex size-8 shrink-0 items-center justify-center font-mono text-[13px] font-semibold',
                    selected
                      ? 'border border-[#0A6B4A]/20 bg-brand-mint-soft text-brand-mint-ink dark:border-transparent dark:bg-brand-mint dark:text-[#07241A]'
                      : 'border border-border text-muted-foreground',
                  )}
                >
                  {index + 1}
                </span>
                <span className="min-w-0">
                  <span className={cn('block text-[15px] font-semibold', selected ? '' : 'text-foreground/85')}>
                    {step.title}
                  </span>
                  <code className="mt-1 block font-mono text-[13px] leading-relaxed break-words text-muted-foreground [overflow-wrap:anywhere]">
                    {step.command}
                  </code>
                </span>
              </button>
            </li>
          );
        })}
      </ol>
      <div className="min-h-[19rem] min-w-0 self-start lg:sticky lg:top-20">
        {current ? current.preview : null}
      </div>
    </div>
  );
}
