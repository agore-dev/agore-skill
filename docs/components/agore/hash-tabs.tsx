'use client';

import { useState, type ReactNode } from 'react';
import { cn } from '@/lib/utils';
import { useHashTab } from '@/components/agore/dark-window';

export interface HashTabItem {
  id: string;
  label: string;
  /** Stable URL hash for this tab (e.g. `new-repo`); two-way synced. */
  hash?: string;
  content: ReactNode;
}

/**
 * HashTabs is the light-surface counterpart of DarkWindow for switching
 * between whole scenarios: one panel is mounted at a time and each tab can
 * own a URL hash so direct links activate the right scenario.
 */
export function HashTabs({
  tabs,
  label,
  className,
}: {
  tabs: HashTabItem[];
  label?: string;
  className?: string;
}) {
  const [active, setActive] = useState(0);
  const current = tabs[active];

  const select = (index: number, options?: { scroll?: boolean }) => {
    setActive(index);
    const hash = tabs[index]?.hash;
    if (hash) {
      const url = `${window.location.pathname}${window.location.search}#${hash}`;
      window.history.replaceState(null, '', url);
    }
    if (options?.scroll) {
      requestAnimationFrame(() => {
        document.getElementById(tabs[index]?.hash ?? '')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
      });
    }
  };

  useHashTab(
    tabs.map((tab) => tab.hash),
    select,
  );

  return (
    <div className={cn('rounded-lg border bg-card', className)}>
      <div role="tablist" aria-label={label} className="flex flex-wrap gap-1 border-b border-border p-2">
        {tabs.map((tab, index) => (
          <button
            key={tab.id}
            id={tab.hash}
            type="button"
            role="tab"
            aria-selected={index === active}
            onClick={() => select(index)}
            className={cn(
              'border px-4 py-1.5 text-[15px] transition-[color,background-color,border-color] duration-200 motion-reduce:transition-none',
              index === active
                ? 'border-primary bg-primary font-medium text-primary-foreground shadow-[0_1px_2px_rgba(17,19,24,0.08)]'
                : 'border-transparent text-muted-foreground hover:border-foreground/15 hover:text-foreground',
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>
      <div role="tabpanel" className="min-w-0 p-4 md:p-6">
        {current ? current.content : null}
      </div>
    </div>
  );
}
