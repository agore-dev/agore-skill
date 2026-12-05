'use client';

import { useEffect, useId, useMemo, useState } from 'react';
import { useTheme } from 'next-themes';
import { cn } from '@/lib/utils';

/**
 * Theme-aware Mermaid renderer.
 *
 * - Client-only: the diagram is rendered in a `useEffect`, so the static
 *   build never evaluates Mermaid on the server and the production export
 *   stays a set of plain HTML pages.
 * - Theme-aware: `mermaid.initialize` runs on every render with colors read
 *   from the site's CSS variables, so light/dark switching re-renders the
 *   SVG in matching colors.
 * - Unique render IDs: `useId()` plus the current theme, so concurrent
 *   renders never collide (Mermaid needs a DOM id per render).
 * - Strict security: `securityLevel: 'strict'` (no click handlers, no
 *   HTML labels interpreted beyond Mermaid's sanitizer).
 * - Error fallback: a syntax error renders the source in a bordered box
 *   with a warning instead of throwing during render.
 */

type MermaidModule = (typeof import('mermaid'))['default'];

let mermaidPromise: Promise<MermaidModule> | null = null;

function loadMermaid(): Promise<MermaidModule> {
  mermaidPromise ??= import('mermaid').then((mod) => mod.default);
  return mermaidPromise;
}

/** Read a CSS custom property from :root with a fallback. */
function cssVar(name: string, fallback: string): string {
  if (typeof window === 'undefined') return fallback;
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return value.length > 0 ? value : fallback;
}

let scratchCanvas: HTMLCanvasElement | null = null;

/** Linear sRGB channel to gamma-encoded byte. */
function gammaEncode(c: number): number {
  const v = c <= 0.0031308 ? 12.92 * c : 1.055 * Math.pow(c, 1 / 2.4) - 0.055;
  return Math.max(0, Math.min(255, Math.round(v * 255)));
}

/** Oklab (L a b) to linear sRGB, using the Oklab → linear-sRGB matrices. */
function oklabToLinearSrgb(L: number, a: number, b: number): [number, number, number] {
  const l_ = L + 0.3963377774 * a + 0.2158037573 * b;
  const m_ = L - 0.1055613458 * a - 0.0638541728 * b;
  const s_ = L - 0.0894841775 * a - 1.291485548 * b;
  const l = l_ * l_ * l_;
  const m = m_ * m_ * m_;
  const s = s_ * s_ * s_;
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ];
}

/** CIE Lab (CSS lab(), D50 white point) to linear sRGB. */
function labToLinearSrgb(L: number, a: number, b: number): [number, number, number] {
  const fy = (L + 16) / 116;
  const fx = fy + a / 500;
  const fz = fy - b / 200;
  const epsilon = 216 / 24389;
  const kappa = 24389 / 27;
  const inv = (t: number) => (t * t * t > epsilon ? t * t * t : (116 * t - 16) / kappa);
  const xr = inv(fx);
  const yr = L > kappa * epsilon ? fy * fy * fy : L / kappa;
  const zr = inv(fz);
  // D50 (2°) white point
  const x = xr * 0.9642956764295677;
  const y = yr;
  const z = zr * 0.8251046025104602;
  // Bradford chromatic adaptation D50 → D65
  const xd = 0.9555766 * x - 0.0230393 * y + 0.0631636 * z;
  const yd = -0.0282895 * x + 1.0099416 * y + 0.0210077 * z;
  const zd = 0.0122982 * x - 0.020483 * y + 1.3299098 * z;
  // XYZ (D65) → linear sRGB
  return [
    3.2404542 * xd - 1.5371385 * yd - 0.4985314 * zd,
    -0.969266 * xd + 1.8760108 * yd + 0.041556 * zd,
    0.0556434 * xd - 0.2040259 * yd + 1.0572252 * zd,
  ];
}

function linearToHex(rgb: [number, number, number]): string {
  return `#${rgb.map((c) => gammaEncode(c).toString(16).padStart(2, '0')).join('')}`;
}

/** Parse `lab(...)`, `oklab(...)`, `oklch(...)` and `lch(...)` to linear sRGB. */
function parseCssModernColor(input: string): [number, number, number] | null {
  const match = input.match(
    /^(lab|oklab|oklch|lch)\(\s*([\d.]+%?)\s+([-\d.]+%?)\s+([-\d.]+)(?:deg)?\s*(?:\/\s*[\d.]+%?)?\s*\)$/i,
  );
  if (!match) return null;
  const fn = match[1].toLowerCase();
  const pct = (raw: string, scale: number) =>
    raw.endsWith('%') ? (Number(raw.slice(0, -1)) / 100) * scale : Number(raw);
  const L = match[2].endsWith('%') ? Number(match[2].slice(0, -1)) : Number(match[2]);
  if (fn === 'lab' || fn === 'lch') {
    const a = pct(match[3], 125);
    const b = pct(match[4], 125);
    if (fn === 'lab') return labToLinearSrgb(L, a, b);
    const h = (Number(match[4].replace(/deg$/, '')) * Math.PI) / 180;
    return labToLinearSrgb(L, a * Math.cos(h), a * Math.sin(h));
  }
  // oklab / oklch: L is 0-1, a/b/C are ±0.4
  const okL = match[2].endsWith('%') ? L / 100 : L;
  if (fn === 'oklab') {
    return oklabToLinearSrgb(okL, pct(match[3], 0.4), pct(match[4], 0.4));
  }
  const c = pct(match[3], 0.4);
  const h = (Number(match[4].replace(/deg$/, '')) * Math.PI) / 180;
  return oklabToLinearSrgb(okL, c * Math.cos(h), c * Math.sin(h));
}

/**
 * Normalize any CSS color (oklch, lab, rgb, hex …) to `#rrggbb`. Mermaid's
 * color parser rejects modern color spaces like the site's oklch tokens,
 * so every color passed to `themeVariables` must go through this. A canvas
 * context serializes any supported color into hex (opaque) or rgba(); returns
 * null when nothing could be parsed.
 */
function colorToHex(input: string): string | null {
  if (typeof window === 'undefined' || input.length === 0) return null;
  if (/^#[0-9a-f]{6}$/i.test(input)) return input;

  const modern = parseCssModernColor(input);
  if (modern) return linearToHex(modern);

  try {
    scratchCanvas ??= document.createElement('canvas');
    const ctx = scratchCanvas.getContext('2d');
    if (!ctx) return null;
    ctx.fillStyle = '#000000';
    ctx.fillStyle = input;
    const normalized = ctx.fillStyle;
    if (typeof normalized === 'string') {
      if (/^#[0-9a-f]{6}$/i.test(normalized)) return normalized;
      const match = normalized.match(/^rgba?\(([^)]+)\)$/i);
      if (match) {
        const parts = match[1].split(/[\s,/]+/).filter(Boolean).slice(0, 3).map(Number);
        if (parts.length === 3 && parts.every((n) => Number.isFinite(n))) {
          const [r, g, b] = parts.map((n) => Math.max(0, Math.min(255, Math.round(n))));
          return `#${((r << 16) | (g << 8) | b).toString(16).padStart(6, '0')}`;
        }
      }
    }
  } catch {
    // fall through
  }
  return modern ? linearToHex(modern) : null;
}

/** Resolve a CSS variable to a hex color Mermaid understands. */function themeColor(name: string, fallbackLight: string, fallbackDark: string, dark: boolean): string {
  const raw = cssVar(name, dark ? fallbackDark : fallbackLight);
  return colorToHex(raw) ?? (dark ? fallbackDark : fallbackLight);
}

export function Mermaid({
  chart,
  className,
  ariaLabel,
}: {
  /** The Mermaid diagram source (without ```mermaid fences). */
  chart: string;
  className?: string;
  /** Accessible description of the diagram for screen readers. */
  ariaLabel?: string;
}) {
  const rawId = useId();
  // Mermaid render ids must be alphanumeric; the React useId format uses `:`.
  const domId = useMemo(() => rawId.replace(/[^a-zA-Z0-9]/g, ''), [rawId]);
  const { resolvedTheme } = useTheme();
  const [svg, setSvg] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setSvg(null);
    setError(null);

    void (async () => {
      try {
        const mermaid = await loadMermaid();
        const dark = resolvedTheme === 'dark';

        // Node fill uses --secondary (light gray in light mode, dark gray in
        // dark mode) with --secondary-foreground text; lines and borders use
        // --muted-foreground. All hex-normalized for Mermaid's parser.
        const background = themeColor('--background', '#ffffff', '#0a0a0a', dark);
        const foreground = themeColor('--foreground', '#18181b', '#fafafa', dark);
        const muted = themeColor('--muted-foreground', '#71717a', '#a1a1aa', dark);
        const border = themeColor('--border', '#e4e4e7', '#3f3f46', dark);
        const nodeBkg = themeColor('--secondary', '#f4f4f5', '#27272a', dark);
        const nodeText = themeColor('--secondary-foreground', '#18181b', '#fafafa', dark);
        const accentBkg = themeColor('--accent', '#f4f4f5', '#27272a', dark);
        const warning = themeColor('--color-fd-warning', '#fef9c3', '#92600a', dark);


        mermaid.initialize({
          startOnLoad: false,
          securityLevel: 'strict',
          fontFamily: cssVar('--font-sans', 'Inter') || 'Inter',
          theme: 'base',
          themeVariables: {
            fontSize: '14px',
            background,
            primaryColor: nodeBkg,
            primaryTextColor: nodeText,
            primaryBorderColor: muted,
            secondaryColor: accentBkg,
            secondaryTextColor: nodeText,
            secondaryBorderColor: muted,
            tertiaryColor: nodeBkg,
            tertiaryTextColor: nodeText,
            tertiaryBorderColor: muted,
            lineColor: muted,
            textColor: foreground,
            mainBkg: nodeBkg,
            nodeBorder: muted,
            nodeTextColor: nodeText,
            clusterBkg: background,
            clusterBorder: border,
            titleColor: foreground,
            edgeLabelBackground: background,
            noteBkgColor: warning,
            noteTextColor: foreground,
            noteBorderColor: muted,
            arrowheadColor: muted,
            sequenceNumberColor: background,
          },
        });

        const { svg: rendered } = await mermaid.render(
          `mermaid-${domId}-${resolvedTheme ?? 'system'}`,
          chart,
        );
        if (!cancelled) {
          setSvg(rendered);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : String(err));
        }
      }
    })();

    return () => {
      cancelled = true;
    };
  }, [chart, domId, resolvedTheme]);

  return (
    <figure
      className={cn(
        'not-prose my-6 overflow-x-auto rounded-lg border bg-fd-card px-4 py-4 text-center',
        className,
      )}
      aria-label={ariaLabel}
      role={ariaLabel ? 'figure' : undefined}
      data-mermaid=""
    >
      {error !== null ? (
        <div className="text-start">
          <p className="mb-2 text-sm font-medium text-fd-warning">
            Mermaid diagram failed to render{error.length > 0 ? `: ${error}` : ''}
          </p>
          <pre className="overflow-x-auto rounded-md bg-fd-muted p-3 text-xs text-fd-muted-foreground">
            {chart}
          </pre>
        </div>
      ) : svg === null ? (
        <div
          className="mx-auto h-24 w-full max-w-lg animate-pulse rounded-md bg-fd-muted"
          aria-hidden
        />
      ) : (
        <div
          className="mx-auto [&_svg]:mx-auto [&_svg]:h-auto [&_svg]:max-w-full"
          dangerouslySetInnerHTML={{ __html: svg }}
        />
      )}
    </figure>
  );
}
