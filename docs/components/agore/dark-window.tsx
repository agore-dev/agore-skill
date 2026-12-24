'use client';

import { useEffect, useState, type ReactNode } from 'react';
import { Check, Copy } from 'lucide-react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

export interface DarkWindowTab {
  id: string;
  /** Tab label in the window's title bar. */
  label: string;
  /** Stable URL hash for this tab (e.g. `ci-sarif`); two-way synced. */
  hash?: string;
  /** Raw text copied by the window-level copy button (hidden when absent). */
  code?: string;
  content: ReactNode;
}

/** Activate the tab whose `hash` matches the location hash, if any. */
export function useHashTab(
  hashes: (string | undefined)[],
  select: (index: number, options?: { scroll?: boolean }) => void,
) {
  useEffect(() => {
    const apply = () => {
      const hash = window.location.hash.replace(/^#/, '');
      if (!hash) return;
      const index = hashes.findIndex((h) => h === hash);
      if (index >= 0) select(index, { scroll: true });
    };
    apply();
    window.addEventListener('hashchange', apply);
    return () => window.removeEventListener('hashchange', apply);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [hashes.join('\n')]);
}

/**
 * DarkWindow is the single deep-charcoal (#111318) focus window a section
 * gets: a tab strip in the title bar switches the body content, one copy
 * button mirrors the active tab's `code`, and every tab may declare a
 * stable URL hash so direct links and back/forward activate it.
 */
export function DarkWindow({
  tabs,
  label,
  className,
}: {
  tabs: DarkWindowTab[];
  /** Accessible name for the tab list. */
  label?: string;
  className?: string;
}) {
  const [active, setActive] = useState(0);
  const [copied, setCopied] = useState(false);
  const { locale } = useI18n();
  const copyLabel = locale === 'zh' ? '复制' : 'Copy';
  const copiedLabel = locale === 'zh' ? '已复制' : 'Copied';
  const current = tabs[active];
  const copyable = Boolean(current?.code);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);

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
    <div
      className={cn(
        'overflow-hidden rounded-lg border border-[#2A2F3B] bg-[#111318] shadow-[0_22px_50px_-42px_rgba(17,19,24,0.55)]',
        className,
      )}
    >
      <div className="flex flex-wrap items-center gap-2 border-b border-[#2A2F3B] bg-[#181B22] px-3 py-2">
        <div
          role="tablist"
          aria-label={label}
          className="flex min-w-0 flex-1 flex-wrap items-center gap-1.5"
        >
          {tabs.map((tab, index) => (
            <button
              key={tab.id}
              id={tab.hash}
              type="button"
              role="tab"
              aria-selected={index === active}
              onClick={() => select(index)}
              className={cn(
                'border px-3 py-1.5 font-mono text-[13px] whitespace-nowrap transition-colors motion-reduce:transition-none',
                index === active
                  ? 'border-brand-mint bg-brand-mint font-semibold text-[#07241A]'
                  : 'border-white/10 text-[#9BA3B0] hover:border-white/25 hover:text-[#F5F5F0]',
              )}
            >
              {tab.label}
            </button>
          ))}
        </div>
        {copyable ? (
          <button
            type="button"
            aria-label={copyLabel}
            onClick={() => {
              if (!current.code) return;
              void navigator.clipboard.writeText(current.code).then(() => setCopied(true));
            }}
            className="inline-flex shrink-0 items-center gap-1.5 border border-white/15 px-2.5 py-1.5 text-[13px] text-[#9BA3B0] transition-colors hover:border-brand-mint/60 hover:text-[#F5F5F0] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-mint"
          >
            {copied ? <Check className="size-3.5" aria-hidden="true" /> : <Copy className="size-3.5" aria-hidden="true" />}
            <span>{copied ? copiedLabel : copyLabel}</span>
          </button>
        ) : null}
      </div>
      <div role="tabpanel" className="min-w-0">
        {current ? current.content : null}
      </div>
      <span role="status" aria-live="polite" className="sr-only">
        {copied ? copiedLabel : ''}
      </span>
    </div>
  );
}
