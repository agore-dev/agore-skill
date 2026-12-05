'use client';

import { Check, Copy } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

export function CopyCommand({
  command,
  className,
}: {
  command: string;
  className?: string;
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
        'group flex items-center justify-between gap-3 rounded-lg border bg-muted/40 px-4 py-3 font-mono text-sm',
        className,
      )}
    >
      <code className="min-w-0 flex-1 overflow-hidden text-foreground/90 [overflow-wrap:anywhere] whitespace-normal">
        <span className="mr-2 select-none text-muted-foreground">$</span>
        {command}
      </code>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label={copyLabel}
        className="shrink-0 text-muted-foreground hover:text-foreground"
        onClick={() => {
          void navigator.clipboard.writeText(command).then(() => setCopied(true));
        }}
      >
        {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
      </Button>
    </div>
  );
}
