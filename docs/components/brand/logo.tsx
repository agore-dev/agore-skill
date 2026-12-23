import Link from 'next/link';
import { AgoreIcon, AgoreMark } from '@/components/agore/agore-mark';
import { cn } from '@/lib/utils';

export { AgoreIcon, AgoreMark };

export function AgoreLogo({
  brandName = 'AGORE',
  brandProduct,
  brandProductClassName: _brandProductClassName,
  className,
  markClassName,
  heightClassName,
  wordClassName: _wordClassName,
  href = '/',
  linkLabel = 'Agore home',
}: {
  brandName?: string;
  brandProduct?: string;
  brandProductClassName?: string;
  className?: string;
  markClassName?: string;
  /** Tailwind height utilities for the lockup when it needs to scale across breakpoints. */
  heightClassName?: string;
  wordClassName?: string;
  href?: string | null;
  /** Accessible name for the wrapper link. */
  linkLabel?: string;
}) {
  const height = markClassName?.startsWith('size-') ? `${Number(markClassName.slice(5)) * 0.25}rem` : '1.5rem';
  const product = brandProduct?.toLowerCase();
  const suffix = product ? `-${product}` : '';
  const alt = `${brandName}${brandProduct ? ` ${brandProduct}` : ''}`;
  const imageClassName = cn('w-auto max-w-none shrink-0', heightClassName);
  const imageStyle = heightClassName ? undefined : { height };
  const inner = (
    <span className={cn('inline-flex shrink-0 items-center leading-none', className)}>
      <img className={cn('block dark:hidden', imageClassName)} style={imageStyle} src={`/brand/agore${suffix}-lockup.svg`} alt={alt} />
      <img className={cn('hidden dark:block', imageClassName)} style={imageStyle} src={`/brand/agore${suffix}-lockup-dark.svg`} alt={alt} />
    </span>
  );

  if (href === null) return inner;

  return (
    <Link
      href={href}
      aria-label={linkLabel}
      className="rounded-none transition-opacity hover:opacity-80 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
    >
      {inner}
    </Link>
  );
}
