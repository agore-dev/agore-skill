'use client';

import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Pause, Play } from 'lucide-react';
import { useI18n } from 'fumadocs-ui/contexts/i18n';
import { useReducedMotionSetting } from '@/components/motion/use-reduced-motion';
import { cn } from '@/lib/utils';

/**
 * VhsDemo embeds a terminal recording rendered by VHS from `docs/vhs/*.tape`
 * into `docs/public/demos/`. Give it the demo `name` (the tape's file stem)
 * and the same `caption`/`alt` you would give a figure.
 *
 * - `format="gif"` (default) renders a lazy-loaded looping `<img>` with a
 *   static final-frame poster for pause and reduced-motion states.
 * - `format="mp4"` renders a muted, looping `<video>` with the same poster.
 *
 * Every recording includes a play/pause control. `prefers-reduced-motion`
 * defaults to the static poster; the final frame stays visible and playback
 * is only started by an explicit user action.
 */

function RecordingToggle({
  playing,
  onToggle,
  dark,
}: {
  playing: boolean;
  onToggle: () => void;
  dark?: boolean;
}) {
  const { locale } = useI18n();
  const zh = locale === 'zh';
  const label = playing
    ? (zh ? '暂停录屏' : 'Pause recording')
    : (zh ? '播放录屏' : 'Play recording');
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-label={label}
      className={cn(
        'inline-flex shrink-0 items-center gap-1.5 rounded-none border px-2.5 py-1 text-[11px] font-medium transition-colors motion-reduce:transition-none',
        dark
          ? 'border-brand-mint/70 bg-[#0a0f17]/95 text-white hover:border-brand-mint hover:bg-[#0a0f17] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-mint'
          : 'border-foreground/25 bg-card text-foreground/80 hover:border-primary hover:text-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring',
      )}
    >
      {playing ? <Pause className="size-3.5" aria-hidden="true" /> : <Play className="size-3.5" aria-hidden="true" />}
      <span>{label}</span>
    </button>
  );
}

export function VhsDemo({
  name,
  caption,
  alt,
  format = 'gif',
  fill = false,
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
  /** Fill a fixed-size parent frame and center the recording inside it. */
  fill?: boolean;
  className?: string;
}) {
  const gif = `/demos/${name}.gif`;
  const mp4 = `/demos/${name}.mp4`;
  const poster = `/demos/${name}-poster.png`;
  const reduceMotion = useReducedMotionSetting();
  const [userPlaying, setUserPlaying] = useState<boolean | null>(null);
  const playing = userPlaying ?? !reduceMotion;
  const toggle = () => setUserPlaying(!playing);
  const videoRef = useRef<HTMLVideoElement>(null);

  useEffect(() => {
    if (format !== 'mp4') return;
    const video = videoRef.current;
    if (!video) return;
    if (playing) void video.play().catch(() => undefined);
    else video.pause();
  }, [format, playing]);

  const mediaClass = fill ? 'h-auto max-h-full w-auto max-w-full' : 'h-auto w-full';
  const gifClass = cn(
    mediaClass,
    userPlaying === true ? 'block' : userPlaying === false ? 'hidden' : 'block motion-reduce:hidden',
  );
  const posterClass = cn(
    mediaClass,
    userPlaying === false ? 'block' : userPlaying === true ? 'hidden' : 'hidden motion-reduce:block',
  );

  return (
    <figure className={cn('not-prose my-6', fill && 'relative flex h-full flex-col', className)}>
      <div
        className={cn(
          'relative overflow-hidden rounded-none border border-foreground/25 bg-[#1e1e2e] [--ring:var(--brand-mint)]',
          fill && 'flex min-h-0 flex-1 items-center justify-center',
        )}
      >
        {format === 'mp4' ? (
          <video
            ref={videoRef}
            className={mediaClass}
            src={mp4}
            poster={poster}
            muted
            loop
            playsInline
            preload="metadata"
            aria-label={alt}
          />
        ) : (
          <>
            {/* Both images share intrinsic dimensions; only the active state is displayed. */}
            <img
              className={gifClass}
              src={gif}
              alt={alt}
              loading="lazy"
              decoding="async"
            />
            <img
              className={posterClass}
              src={poster}
              alt={alt}
              loading="lazy"
              decoding="async"
            />
          </>
        )}
        {fill ? (
          <div className="absolute end-2 bottom-2 z-10">
            <RecordingToggle playing={playing} onToggle={toggle} dark />
          </div>
        ) : null}
      </div>
      {!fill && caption !== undefined ? (
        <figcaption className="mt-2 flex flex-wrap items-start justify-between gap-2 text-sm text-fd-muted-foreground">
          <div className="min-w-0 flex-1">{caption}</div>
          <RecordingToggle playing={playing} onToggle={toggle} />
        </figcaption>
      ) : null}
      {!fill && caption === undefined ? (
        <div className="mt-2 flex justify-end">
          <RecordingToggle playing={playing} onToggle={toggle} />
        </div>
      ) : null}
    </figure>
  );
}
