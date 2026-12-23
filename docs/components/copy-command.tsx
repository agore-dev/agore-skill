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
        'group flex items-center justify-between gap-3 rounded-none border px-4 py-3 font-mono text-sm',
        dark ? 'border-brand-mint bg-white/[0.045] shadow-[5px_5px_0_var(--brand-periwinkle)] [--ring:var(--brand-mint)]' : 'bg-muted/40',
        className,
      )}
    >
      <code
        className={cn(
          'min-w-0 flex-1 overflow-hidden [overflow-wrap:anywhere] whitespace-normal',
          dark ? 'text-white/90' : 'text-foreground/90',
        )}
      >
        <span
          className={cn(
            'mr-2 select-none',
            dark ? 'text-white/60' : 'text-muted-foreground',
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
            ? 'text-white/60 hover:text-white focus-visible:outline-brand-mint'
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
