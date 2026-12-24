'use client';

export interface AgoreLanguageItem {
  value: string; label: string; href: string; hrefLang?: string; active?: boolean;
}
export interface AgoreLanguageSwitcherProps {
  items: AgoreLanguageItem[]; ariaLabel?: string;
  onSelect?: (value: string) => void; className?: string;
}

/** Square locale switcher; renders nothing with fewer than two locales. */
export function AgoreLanguageSwitcher({ items, ariaLabel = 'Language', onSelect, className }: AgoreLanguageSwitcherProps) {
  if (items.length < 2) return null;
  return (
    <div role="group" aria-label={ariaLabel}
      className={['inline-flex shrink-0 items-center gap-0.5 rounded-none border border-border bg-card p-0.5', className].filter(Boolean).join(' ')}>
      {items.map((item) => (
        <a key={item.value} href={item.href} hrefLang={item.hrefLang ?? item.value} lang={item.value}
          aria-current={item.active ? 'true' : undefined} onClick={() => onSelect?.(item.value)}
          className={['rounded-none px-2 py-1 text-[13px] leading-none font-medium whitespace-nowrap transition-colors focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-ring',
            item.active ? 'bg-brand-mint font-semibold text-[#111318]' : 'text-muted-foreground hover:bg-muted hover:text-foreground'].join(' ')}>
          {item.label}
        </a>
      ))}
    </div>
  );
}
