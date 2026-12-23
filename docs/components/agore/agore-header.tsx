'use client';

import * as React from 'react';
import Link from 'next/link';
import { ArrowUpRight, Menu, X } from 'lucide-react';
import { AgoreLogo } from '@/components/brand/logo';

export interface AgoreHeaderNavItem { label: string; href: string; active?: boolean }
export interface AgoreHeaderCta { label: string; href: string; external?: boolean }
export interface AgoreHeaderProduct { label: string; className?: string }
export interface AgoreHeaderProps {
  homeHref?: string; brandName?: string; product?: AgoreHeaderProduct; brandLabel?: string;
  navLabel?: string; navItems?: AgoreHeaderNavItem[]; actions?: React.ReactNode;
  cta?: AgoreHeaderCta | React.ReactNode | null; menuLabel?: string; closeLabel?: string;
  children?: React.ReactNode; mobileFooter?: React.ReactNode; className?: string;
}

/** Props-driven Agore header with scroll styling and a mobile panel. */
export function AgoreHeader({
  homeHref = '/', brandName = 'AGORE', product, brandLabel = 'Agore home',
  navLabel = 'Main', navItems = [], actions, cta, menuLabel = 'Open menu', closeLabel = 'Close menu',
  children, mobileFooter, className,
}: AgoreHeaderProps) {
  const [scrolled, setScrolled] = React.useState(false);
  const [open, setOpen] = React.useState(false);
  const triggerRef = React.useRef<HTMLButtonElement>(null);
  const dialogRef = React.useRef<HTMLDialogElement>(null);
  const closeButtonRef = React.useRef<HTMLButtonElement>(null);

  React.useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 8);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  React.useEffect(() => {
    if (!open) return;
    const dialog = dialogRef.current;
    if (!dialog) return;
    const trigger = triggerRef.current;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    if (!dialog.open) dialog.showModal();
    closeButtonRef.current?.focus({ preventScroll: true });

    const desktop = window.matchMedia('(min-width: 768px)');
    const closeOnDesktop = () => {
      if (desktop.matches) setOpen(false);
    };
    desktop.addEventListener('change', closeOnDesktop);

    /* Native modal dialogs make the page inert; also mark sibling trees explicitly for AT. */
    const inerted: Element[] = [];
    let node: Element | null = dialog;
    while (node?.parentElement && node !== document.body) {
      const parent: Element = node.parentElement;
      for (const sibling of Array.from(parent.children)) {
        if (sibling === node || sibling.contains(dialog)) continue;
        if (['SCRIPT', 'STYLE', 'LINK', 'NEXT-ROUTE-ANNOUNCER'].includes(sibling.tagName)) continue;
        if (sibling.hasAttribute('aria-live') || sibling.hasAttribute('inert')) continue;
        sibling.setAttribute('inert', '');
        inerted.push(sibling);
      }
      node = parent;
    }

    return () => {
      desktop.removeEventListener('change', closeOnDesktop);
      inerted.forEach((element) => element.removeAttribute('inert'));
      document.body.style.overflow = previousOverflow;
      if (dialog.open) dialog.close();
      if (trigger?.isConnected) trigger.focus({ preventScroll: true });
    };
  }, [open]);

  const brand = (
    <AgoreLogo
      href={null}
      brandName={brandName}
      brandProduct={product?.label}
      brandProductClassName={product?.className}
      heightClassName="h-5 sm:h-6"
    />
  );

  const desktopCta = cta && React.isValidElement(cta) ? cta : cta ? (
    <Link href={(cta as AgoreHeaderCta).href}
      {...((cta as AgoreHeaderCta).external ? { target: '_blank', rel: 'noreferrer' } : {})}
      className="hidden h-8 items-center justify-center gap-1.5 rounded-none border border-primary bg-primary px-4 text-[0.8125rem] font-medium whitespace-nowrap text-primary-foreground shadow-[3px_3px_0_var(--brand-periwinkle)] transition-[transform,box-shadow,background-color] motion-reduce:transition-none motion-safe:hover:-translate-y-px hover:bg-primary/90 motion-safe:hover:shadow-[4px_4px_0_var(--brand-periwinkle)] motion-safe:active:translate-y-0 motion-safe:active:shadow-[2px_2px_0_var(--brand-periwinkle)] sm:inline-flex">
      {(cta as AgoreHeaderCta).label}<ArrowUpRight className="size-3.5" />
    </Link>
  ) : null;

  return (
    <header className={['sticky top-0 z-50 border-b transition-[background-color,border-color,backdrop-filter] duration-300',
      scrolled ? 'sticky-nav border-border/80' : 'border-transparent bg-background/0', className].filter(Boolean).join(' ')}>
      <div className="container-page flex h-16 items-center justify-between gap-2 max-sm:px-2 sm:gap-4">
        <div className="flex min-w-0 items-center gap-7">
          <Link href={homeHref} aria-label={brandLabel}
            className="shrink-0 rounded-none transition-opacity hover:opacity-80 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring">
            {brand}
          </Link>
          {navItems.length > 0 ? (
            <nav className="hidden items-center gap-1 md:flex" aria-label={navLabel}>
              {navItems.map((item) => (
                <Link key={item.href} href={item.href} aria-current={item.active ? 'page' : undefined}
                  className={item.active
                    ? 'rounded-none border border-primary bg-primary px-3 py-1.5 text-[0.8125rem] font-medium text-primary-foreground transition-colors'
                    : 'rounded-none border border-transparent px-3 py-1.5 text-[0.8125rem] font-medium text-muted-foreground transition-colors hover:border-border hover:bg-muted/60 hover:text-foreground'}>
                  {item.label}
                </Link>
              ))}
            </nav>
          ) : null}
        </div>
        <div className="flex shrink-0 items-center gap-0.5 sm:gap-1.5">
          {actions}
          {desktopCta}
          <button ref={triggerRef} type="button" onClick={() => setOpen(true)} aria-label={menuLabel} aria-expanded={open} aria-haspopup="dialog" aria-controls="agore-mobile-menu"
            className="inline-flex size-8 items-center justify-center rounded-none border border-transparent text-muted-foreground transition-colors hover:border-border hover:bg-muted hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring md:hidden">
            <Menu className="size-4" aria-hidden="true" />
          </button>
        </div>
      </div>

      {open ? (
        <dialog
          ref={dialogRef}
          id="agore-mobile-menu"
          role="dialog"
          aria-modal="true"
          aria-label={navLabel}
          onCancel={(event) => {
            event.preventDefault();
            setOpen(false);
          }}
          onClick={(event) => {
            if (event.target === event.currentTarget) setOpen(false);
          }}
          className="agore-mobile-menu"
        >
          <div className="ml-auto flex h-full w-[86%] max-w-sm flex-col border-l-2 border-border bg-background shadow-[-5px_0_0_var(--brand-periwinkle)]">
            <div className="flex h-16 shrink-0 items-center justify-between border-b border-border px-4">
              <Link href={homeHref} aria-label={brandLabel} onClick={() => setOpen(false)}>{brand}</Link>
              <button ref={closeButtonRef} type="button" onClick={() => setOpen(false)} aria-label={closeLabel}
                className="inline-flex size-8 items-center justify-center rounded-none border border-border text-muted-foreground transition-colors hover:border-primary hover:bg-muted hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring">
                <X className="size-4" aria-hidden="true" />
              </button>
            </div>
            <div className="flex flex-1 flex-col overflow-y-auto">
              {navItems.length > 0 ? (
                <nav className="flex flex-col gap-1 px-4 pt-4" aria-label={navLabel}>
                  {navItems.map((item) => (
                    <Link key={item.href} href={item.href} onClick={() => setOpen(false)}
                      aria-current={item.active ? 'page' : undefined}
                      className={item.active
                        ? 'rounded-none border border-primary bg-primary px-3 py-2.5 text-sm font-medium text-primary-foreground transition-colors'
                        : 'rounded-none border border-transparent px-3 py-2.5 text-sm font-medium text-foreground/85 transition-colors hover:border-border hover:bg-muted'}>
                      {item.label}
                    </Link>
                  ))}
                </nav>
              ) : null}
              {children ? <div className="mx-4 mt-2 border-t border-border pt-4">{children}</div> : null}
            </div>
            {mobileFooter ? <div className="mt-auto border-t border-border p-4">{mobileFooter}</div> : null}
          </div>
        </dialog>
      ) : null}
    </header>
  );
}
