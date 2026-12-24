'use client';

import { useEffect, useState, type ReactNode } from 'react';
import { Check, Copy } from 'lucide-react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

export interface DarkWindowTab {
  id: string;
  /** Tab label in the window's title bar. */
  label: string;
  /** Raw text copied by the window-level copy button (hidden when absent). */
  code?: string;
  content: ReactNode;
}

/**
 * DarkWindow is the single deep-charcoal (#111318) focus window a section
 * gets: a tab strip in the title bar switches the body content, and one
 * copy button mirrors the active tab's `code`. Sections must never stack
 * several of these — one window per section keeps the page breathable.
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
              type="button"
              role="tab"
              aria-selected={index === active}
              onClick={() => setActive(index)}
              className={cn(
                'border px-3 py-1.5 font-mono text-[13px] transition-colors motion-reduce:transition-none',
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
