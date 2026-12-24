import * as React from 'react';
import Link from 'next/link';
import { AgoreLogo } from '@/components/brand/logo';

export interface AgoreFooterLink { label: string; href: string; external?: boolean }
export interface AgoreFooterProps extends React.ComponentProps<'footer'> {
  productName?: string; productLabel?: string; tagline?: string; description?: string; note?: string;
  homeHref?: string; homeLabel?: string; columns?: { title: string; links: AgoreFooterLink[] }[];
}

/** Shared Agore footer; colours come from host theme tokens. */
export function AgoreFooter({
  productName = 'Agore', productLabel, tagline, description, note, homeHref = '/', homeLabel = 'Agore home', columns = [], className, ...props
}: AgoreFooterProps) {
  const product =
    productLabel ??
    (productName.toLowerCase() === 'agore'
      ? null
      : productName.replace(/^agore-/i, '').toUpperCase());
  const productDisplay = product
    ? `Agore ${product.charAt(0)}${product.slice(1).toLowerCase()}`
    : productName;
  const blurb = description ?? tagline;
  return (
    <footer data-agore-footer="" className={['mt-auto border-t border-border bg-card', className].filter(Boolean).join(' ')} {...props}>
      <div className="container-page py-12 md:py-14">
        <div className="grid gap-10 lg:grid-cols-[1.1fr_2fr]">
          <div className="max-w-sm">
            <Link href={homeHref} aria-label={homeLabel} className="inline-flex items-center rounded-none transition-opacity hover:opacity-80">
              <AgoreLogo href={null} brandName={productName} brandProduct={product ?? undefined} markClassName="size-6" />
            </Link>
            {blurb ? <p className="mt-4 text-[15px] leading-relaxed text-muted-foreground">{blurb}</p> : null}
          </div>
          {columns.length > 0 ? (
            <div className="grid grid-cols-2 gap-8 sm:grid-cols-3">
              {columns.map((column) => (
                <div key={column.title}>
                  <h3 className="flex items-center gap-2 border-b border-border pb-3 font-mono text-[13px] font-medium tracking-[0.16em] text-muted-foreground uppercase">
                    <span className="size-1.5 shrink-0 bg-brand-mint" aria-hidden="true" />
                    {column.title}
                  </h3>
                  <ul className="mt-4 space-y-2.5">
                    {column.links.map((link) => (
                      <li key={`${column.title}:${link.href}:${link.label}`}>
                        {link.external ? (
                          <a href={link.href} target="_blank" rel="noreferrer" className="text-[13px] text-foreground/70 transition-colors hover:text-foreground hover:underline hover:decoration-brand-mint hover:decoration-2 hover:underline-offset-4">{link.label}</a>
                        ) : (
                          <Link href={link.href} className="text-[13px] text-foreground/70 transition-colors hover:text-foreground hover:underline hover:decoration-brand-mint hover:decoration-2 hover:underline-offset-4">{link.label}</Link>
                        )}
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          ) : null}
        </div>
        <div className="mt-12 flex flex-col gap-2 border-t border-foreground/15 pt-6 text-[13px] text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
          <p>© {new Date().getFullYear()} {productDisplay}</p>
          {note ? <p>{note}</p> : null}
        </div>
      </div>
    </footer>
  );
}
