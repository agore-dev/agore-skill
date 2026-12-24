'use client';

import { usePathname } from 'next/navigation';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { buttonVariants } from 'fumadocs-ui/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from 'fumadocs-ui/components/ui/popover';
import type { LanguageSelectProps, LanguageSelectTextProps } from 'fumadocs-ui/layouts/shared/slots/language-select';
import { cn } from '@/lib/utils';

/** Brand-styled language selector with a named dialog and current-language state. */
export function AgoreLanguageSelect({ className, variant = 'ghost', children, ...rest }: LanguageSelectProps) {
  const context = useI18n();
  const pathname = usePathname() ?? '/';
  const locales = context.locales ?? [];
  const chooseLanguage = context.locale === 'zh' ? '选择语言' : 'Choose a language';
  const localeHref = (locale: string) => `/${locale}${pathname.replace(/^\/(en|zh)(?=\/|$)/, '')}`;
  return (
    <Popover>
      <PopoverTrigger
        type="button"
        className={(state) =>
          cn(
            buttonVariants({ variant }),
            'gap-1.5 rounded-none p-1.5',
            state.open && 'bg-fd-accent',
            className,
          )
        }
        {...rest}
      >
        {children}
        <span className="sr-only">{chooseLanguage}</span>
      </PopoverTrigger>
      <PopoverContent
        align="start"
        sideOffset={6}
        aria-label={chooseLanguage}
        className="agore-popover flex flex-col gap-0.5 p-1"
      >
        <p className="p-2 font-sans text-[13px] font-medium text-muted-foreground" aria-hidden="true">
          {chooseLanguage}
        </p>
        {locales.map((item) => {
          const active = item.locale === context.locale;
          return (
            <a
              key={item.locale}
              href={localeHref(item.locale)}
              lang={item.locale}
              hrefLang={item.locale}
              aria-current={active ? 'true' : undefined}
              className={cn(
                'rounded-none border px-2 py-1.5 text-start text-[15px] transition-colors',
                active
                  ? 'border-primary bg-brand-mint-soft font-medium text-brand-mint-ink dark:bg-primary dark:text-primary-foreground'
                  : 'border-transparent text-muted-foreground hover:border-border hover:bg-muted hover:text-foreground',
              )}
            >
              {item.name}
            </a>
          );
        })}
      </PopoverContent>
    </Popover>
  );
}

export function AgoreLanguageSelectText({ ...props }: LanguageSelectTextProps) {
  const { locales, locale } = useI18n();
  const text = locales?.find((item) => item.locale === locale)?.name;
  return (
    <span lang={locale} {...props}>
      {text}
    </span>
  );
}
