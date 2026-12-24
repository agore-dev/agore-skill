import * as React from 'react';

/**
 * HeroBadge is the single-layer eyebrow above every hero: one mint dot plus
 * a short uppercase label. No borders, no nested colour blocks — the same
 * restrained mark on the landing page and all three feature pages.
 */
export function HeroBadge({ children }: { children: React.ReactNode }) {
  return (
    <p className="inline-flex items-center gap-2.5 font-mono text-[13px] font-medium tracking-[0.18em] uppercase text-muted-foreground">
      <span className="size-1.5 shrink-0 rounded-full bg-brand-mint" aria-hidden="true" />
      {children}
    </p>
  );
}
