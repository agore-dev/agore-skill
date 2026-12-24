'use client';

import { Check, Copy } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

export function CopyCommand({
  command,
  className,
  dark = false,
}: {
  command: string;
  className?: string;
  /** Render on the dark brand-night surfaces of the landing hero. */
  dark?: boolean;
}) {
  const [copied, setCopied] = useState(false);
  const { locale } = useI18n();
  const copyLabel = locale === 'zh' ? '复制命令' : 'Copy command';
  const copiedLabel = locale === 'zh' ? '已复制命令' : 'Command copied';

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);

  return (
    <div
      className={cn(
        'group flex items-center justify-between gap-3 rounded-none border px-4 py-3.5 font-mono text-[15px]',
        dark
          ? 'border-[#2A2F3B] bg-[#111318] text-[#F5F5F0] shadow-[0_22px_50px_-42px_rgba(17,19,24,0.65)] [--ring:var(--brand-mint)]'
          : 'bg-muted/40',
        className,
      )}
    >
      <code
        className={cn(
          'min-w-0 flex-1 overflow-hidden [overflow-wrap:anywhere] whitespace-normal',
          dark ? 'text-[#F5F5F0]/90' : 'text-foreground/90',
        )}
      >
        <span
          className={cn(
            'mr-2.5 select-none',
            dark ? 'text-[#9BA3B0]' : 'text-muted-foreground',
          )}
        >
          $
        </span>
        {command}
      </code>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={copyLabel}
        className={cn(
          'shrink-0 rounded-none transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:ring-0 motion-reduce:transition-none',
          dark
            ? 'text-[#9BA3B0] hover:bg-white/[0.06] hover:text-[#F5F5F0] focus-visible:outline-brand-mint'
            : 'text-muted-foreground hover:text-foreground focus-visible:outline-ring',
        )}
        onClick={() => {
          void navigator.clipboard.writeText(command).then(() => setCopied(true));
        }}
      >
        {copied ? <Check className="size-4" aria-hidden="true" /> : <Copy className="size-4" aria-hidden="true" />}
      </Button>
      <span role="status" aria-live="polite" className="sr-only">
        {copied ? copiedLabel : ''}
      </span>
    </div>
  );
}
