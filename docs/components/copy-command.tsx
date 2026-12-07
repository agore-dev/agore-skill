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

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);

  return (
    <div
      className={cn(
        'group flex items-center justify-between gap-3 rounded-lg border px-4 py-3 font-mono text-sm',
        dark ? 'border-white/12 bg-white/[0.045]' : 'bg-muted/40',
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
            dark ? 'text-white/40' : 'text-muted-foreground',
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
          'shrink-0',
          dark
            ? 'text-white/50 hover:text-white'
            : 'text-muted-foreground hover:text-foreground',
        )}
        onClick={() => {
          void navigator.clipboard.writeText(command).then(() => setCopied(true));
        }}
      >
        {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
      </Button>
    </div>
  );
}
