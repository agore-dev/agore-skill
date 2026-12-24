import { highlight } from 'fumadocs-core/highlight';
import { cn } from '@/lib/utils';

/**
 * HighlightedCode renders a YAML / Shell / JSON snippet with Shiki at build
 * time (zero client JavaScript) on the shared deep-charcoal surface. The
 * theme's own background is dropped so the surrounding #111318 window shows
 * through, and padding stays symmetric at px-6.
 */
export async function HighlightedCode({  code,
  lang,
  className,
}: {
  code: string;
  lang: 'yaml' | 'bash' | 'shell' | 'json';
  className?: string;
}) {
  const nodes = await highlight(code, {
    lang,
    theme: 'github-dark-default',
    components: {
      pre: (props: React.ComponentProps<'pre'>) => {
        const { style: _style, className: preClassName, ...rest } = props;
        return (
          <pre
            {...rest}
            className={cn(
              'shiki m-0 overflow-x-auto bg-transparent px-6 py-4 font-mono text-[13px] leading-relaxed',
              preClassName,
            )}
          />
        );
      },
    },
  });

  return <div className={cn('min-w-0', className)}>{nodes}</div>;
}
