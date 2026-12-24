'use client';

import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { Check, Copy, TerminalSquare } from 'lucide-react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { cn } from '@/lib/utils';

/**
 * Terminal renders a command/output transcript as a terminal window:
 *
 * <Terminal title="agore-skill init --yes">
 *   <TerminalLine type="command">agore-skill init --yes</TerminalLine>
 *   <TerminalLine type="output" tone="success">✓ Created agore.yaml</TerminalLine>
 *   <TerminalLine type="output" noWrap>╭──────────────╮</TerminalLine>
 * </Terminal>
 *
 * - `title` labels the window (traffic lights + monospaced title).
 * - Command lines carry a `$` prompt and a copy button.
 * - `tone` colors output lines: success / warning / error / muted.
 * - Output wraps by default (`whitespace-pre-wrap`); pass `noWrap` for
 *   aligned ASCII panels, which then scroll horizontally.
 * - `dark` on the window makes every line render for the fixed deep-charcoal
 *   surface; a line-level `dark` prop overrides the inherited value.
 */

const TerminalDarkContext = createContext<boolean | undefined>(undefined);

export type TerminalLineTone = 'default' | 'success' | 'warning' | 'error' | 'muted';

function toPlainText(node: ReactNode): string {
  if (node === null || node === undefined || node === false || node === true) return '';
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(toPlainText).join('');
  if (typeof node === 'object' && 'props' in node) {
    const element = node as { props?: { children?: ReactNode } };
    return toPlainText(element.props?.children);
  }
  return '';
}

const toneClasses: Record<TerminalLineTone, string> = {
  default: '',
  success: 'text-emerald-700 dark:text-emerald-400',
  warning: 'text-amber-700 dark:text-amber-400',
  error: 'text-red-700 dark:text-red-400',
  muted: 'text-fd-muted-foreground',
};

/* Fixed deep-charcoal (#111318) surfaces render dark tones in both themes. */
const toneClassesDark: Record<TerminalLineTone, string> = {
  default: 'text-[#C9CFD9]',
  success: 'text-emerald-400',
  warning: 'text-amber-400',
  error: 'text-red-400',
  muted: 'text-[#9BA3B0]',
};

function CopyLineButton({ text, dark = false }: { text: string; dark?: boolean }) {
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
    <>
      <button
        type="button"
        aria-label={copyLabel}
        className={cn(
          'absolute inset-y-0 end-0 my-auto hidden size-7 items-center justify-center rounded-none opacity-0 transition-opacity group-hover/line:opacity-100 focus-visible:opacity-100 md:flex',
          dark
            ? 'text-[#9BA3B0] hover:text-[#F5F5F0] focus-visible:outline-brand-mint'
            : 'text-fd-muted-foreground hover:text-fd-foreground',
        )}
        onClick={() => {
          void navigator.clipboard.writeText(text).then(() => setCopied(true));
        }}
      >
        {copied ? <Check className="size-3.5" aria-hidden="true" /> : <Copy className="size-3.5" aria-hidden="true" />}
      </button>
      <span role="status" aria-live="polite" className="sr-only">
        {copied ? copiedLabel : ''}
      </span>
    </>
  );
}

export function TerminalLine({
  type = 'output',
  tone = 'default',
  noWrap = false,
  dark,
  prompt,
  children,
  className,
}: {
  /** `command` renders a copyable `$` prompt line; `output` is a result line. */
  type?: 'command' | 'output';
  tone?: TerminalLineTone;
  /** Disable wrapping — used for aligned ASCII panels; the box scrolls. */
  noWrap?: boolean;
  /** Render on a fixed deep-charcoal surface regardless of the active theme.
   *  Omit to inherit the surrounding `Terminal` window's setting. */
  dark?: boolean;
  /** Override the prompt glyph; empty string hides it. */
  prompt?: string;
  children: ReactNode;
  className?: string;
}) {
  const isCommand = type === 'command';
  const text = toPlainText(children);
  const promptGlyph = prompt ?? (isCommand ? '$' : undefined);
  const inheritedDark = useContext(TerminalDarkContext);
  const isDark = dark ?? inheritedDark ?? false;

  return (
    <div className="group/line relative flex">
      <pre
        className={cn(
          'min-w-0 flex-1 px-2 py-0.5 text-[0.8125rem] leading-relaxed',
          noWrap ? 'whitespace-pre' : 'whitespace-pre-wrap [overflow-wrap:anywhere]',
          isCommand
            ? isDark
              ? 'font-semibold text-[#F5F5F0]'
              : 'font-semibold text-fd-foreground'
            : isDark
              ? toneClassesDark[tone]
              : toneClasses[tone],
          className,
        )}
      >
        {promptGlyph !== undefined && promptGlyph.length > 0 && (
          <span className={cn('me-2 select-none', isDark ? 'text-[#9BA3B0]' : 'text-fd-muted-foreground')}>
            {promptGlyph}
          </span>
        )}
        {children}
      </pre>
      {isCommand && text.length > 0 && <CopyLineButton text={text} dark={isDark} />}
    </div>
  );
}

export function Terminal({
  title,
  tone = 'default',
  dark = false,
  className,
  children,
}: {
  /** Window title, shown in the title bar. */
  title?: string;
  className?: string;
  tone?: TerminalLineTone;
  /** Render as a fixed deep-charcoal (#111318) window in both themes. */
  dark?: boolean;
  children: ReactNode;
}) {
  return (
    <TerminalDarkContext.Provider value={dark}>
      <figure
        className={cn(
          'not-prose my-6 overflow-hidden rounded-lg border',
          dark ? 'border-[#2A2F3B] bg-[#111318]' : 'bg-fd-muted/30',
          className,
        )}
        data-terminal=""
        aria-label={title}
      >
      <figcaption
        className={cn(
          'flex items-center gap-2 border-b px-3 py-2',
          dark ? 'border-[#2A2F3B] bg-[#181B22]' : 'bg-fd-muted/60',
        )}
      >
        <span className="flex gap-1.5" aria-hidden>
          <span className="size-2.5 rounded-full bg-red-400/90 dark:bg-red-500/70" />
          <span className="size-2.5 rounded-full bg-amber-400/90 dark:bg-amber-500/70" />
          <span className="size-2.5 rounded-full bg-emerald-400/90 dark:bg-emerald-500/70" />
        </span>
        {title !== undefined && (
          <span
            className={cn(
              'flex min-w-0 items-center gap-1.5 truncate text-[13px] font-mono',
              dark ? 'text-[#9BA3B0]' : 'text-fd-muted-foreground',
            )}
          >
            <TerminalSquare className="size-3.5 shrink-0" />
            <span className="truncate">{title}</span>
          </span>
        )}
      </figcaption>
      <div
        className={cn('agore-scroll-region overflow-x-auto px-2 py-2', toneClasses[tone])}
        tabIndex={0}
        role="group"
        aria-label={title ?? 'Terminal output'}
      >
        {children}
      </div>
      </figure>
    </TerminalDarkContext.Provider>
  );
}
