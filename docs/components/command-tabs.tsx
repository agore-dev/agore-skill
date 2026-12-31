'use client';

import type { ReactNode } from 'react';
import { Tab, Tabs } from 'fumadocs-ui/components/tabs';
import { cn } from '@/lib/utils';

/**
 * CommandTabs presents alternative commands side by side — e.g.
 * Homebrew installation vs building from source, or snapshot vs tagged
 * releases — using Fumadocs Tabs:
 *
 * <CommandTabs items={['Homebrew (recommended)', 'Build from source']}>
 *   <Tab>
 *     <Terminal>…</Terminal>
 *   </Tab>
 *   <Tab>
 *     <Terminal>…</Terminal>
 *   </Tab>
 * </CommandTabs>
 *
 * Labels come from `items`; each `Tab` (index-matched) holds one variant.
 */
export function CommandTabs({
  items,
  label,
  className,
  children,
}: {
  /** Tab labels, in the same order as the `Tab` children. */
  items: string[];
  /** Optional text shown before the tab list. */
  label?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <Tabs
      items={items}
      label={label}
      className={cn('my-6 gap-0 rounded-lg border', className)}
      data-commandtabs=""
    >
      {children}
    </Tabs>
  );
}
