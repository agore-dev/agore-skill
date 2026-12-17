import type { ReactNode } from 'react';
import { cn } from '@/lib/utils';

/**
 * VhsDemo embeds a terminal recording rendered by VHS from `docs/vhs/*.tape`
 * into `docs/public/demos/`. Give it the demo `name` (the tape's file stem)
 * and the same `caption`/`alt` you would give a figure.
 *
 * <VhsDemo
 *   name="create"
 *   caption="Scaffolding a skill through the interactive create form."
 *   alt="Terminal recording: agore-skill create opens a form where a skill name, description, trigger and template are filled in, then the generated files are listed."
 * />
 *
 * - `format="gif"` (default) renders a lazy-loaded looping `<img>` — the
 *   workhorse for docs pages.
 * - `format="mp4"` renders a muted, autoplaying, looping `<video>` with the
 *   GIF as its poster — lighter on bandwidth, used on the landing page.
 *
 * Both formats are rendered by the same tape (`Output` is repeatable in
 * VHS), so the two never drift apart. The frame keeps a dark backdrop and a
 * rounded border in both themes because the recordings carry their own
 * terminal theme (Catppuccin Mocha).
 */

export function VhsDemo({
  name,
  caption,
  alt,
  format = 'gif',
  className,
}: {
  /** Demo name = tape file stem in `docs/vhs/`; loads `/demos/<name>.gif|.mp4`. */
  name: string;
  /** Accessible description for screen readers (the `alt` of the recording). */
  alt: string;
  /** Optional figure caption shown under the recording. */
  caption?: ReactNode;
  /** `gif` (default) or `mp4`. */
  format?: 'gif' | 'mp4';
  className?: string;
}) {
  const gif = `/demos/${name}.gif`;
  const mp4 = `/demos/${name}.mp4`;

  return (
    <figure className={cn('not-prose my-6', className)}>
      <div className="overflow-hidden rounded-lg border bg-[#1e1e2e]">
        {format === 'mp4' ? (
          <video
            className="block h-auto w-full"
            src={mp4}
            poster={gif}
            autoPlay
            muted
            loop
            playsInline
            preload="metadata"
            aria-label={alt}
          />
        ) : (
          /* No width/height hints: every tape sizes its window to its own
             output, so the intrinsic GIF dimensions are the only truth. */
          <img
            className="block h-auto w-full"
            src={gif}
            alt={alt}
            loading="lazy"
            decoding="async"
          />
        )}
      </div>
      {caption !== undefined && (
        <figcaption className="mt-2 text-sm text-fd-muted-foreground">{caption}</figcaption>
      )}
    </figure>
  );
}
