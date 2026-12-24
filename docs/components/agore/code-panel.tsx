'use client';

import { useEffect, useState, type ReactNode } from 'react';
import { Check, Copy, FileCode2 } from 'lucide-react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

/**
 * CodePanel shows a static config or workflow snippet inside the same
 * deep-charcoal (#111318) frame the VHS recordings use, with a copy
 * control in the title bar. Pass the raw code as `code` (copied verbatim)
 * and the rendered lines as children.
 */
export function CodePanel({
  title,
  code,
  children,
  className,
}: {
  /** Window title, shown in the title bar. */
  title?: string;
  /** Raw snippet copied to the clipboard, verbatim. */
  code: string;
  children: ReactNode;
  className?: string;
}) {
  const [copied, setCopied] = useState(false);
  const { locale } = useI18n();
  const copyLabel = locale === 'zh' ? '复制代码' : 'Copy code';
  const copiedLabel = locale === 'zh' ? '已复制代码' : 'Code copied';

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);

  return (
    <figure
      className={cn('not-prose my-6 overflow-hidden rounded-lg border border-[#2A2F3B] bg-[#111318]', className)}
      aria-label={title}
    >
      <figcaption className="flex items-center gap-2 border-b border-[#2A2F3B] bg-[#181B22] px-3 py-2">
        <span className="flex min-w-0 flex-1 items-center gap-1.5 text-[13px] font-mono text-[#9BA3B0]">
          <FileCode2 className="size-3.5 shrink-0" aria-hidden="true" />
          {title !== undefined && <span className="truncate">{title}</span>}
        </span>
        <button
          type="button"
          aria-label={copyLabel}
          onClick={() => {
            void navigator.clipboard.writeText(code).then(() => setCopied(true));
          }}
          className="inline-flex shrink-0 items-center gap-1 rounded-none border border-white/15 px-2 py-1 text-[13px] text-[#9BA3B0] transition-colors hover:border-brand-mint/60 hover:text-[#F5F5F0] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-mint"
        >
          {copied ? <Check className="size-3.5" aria-hidden="true" /> : <Copy className="size-3.5" aria-hidden="true" />}
          <span>{copied ? copiedLabel : copyLabel}</span>
        </button>
      </figcaption>
      <div className="agore-scroll-region overflow-x-auto px-4 py-3" role="group" aria-label={title ?? 'Code snippet'}>
        {children}
      </div>
      <span role="status" aria-live="polite" className="sr-only">
        {copied ? copiedLabel : ''}
      </span>
    </figure>
  );
}
