import { createGetUrl } from 'fumadocs-core/source';
import { i18n } from './i18n';

export const appName = 'agore-skill';
export const appTagline = 'Ship Agent Skills like software';
export const docsRoute = '/docs';
export const docsImageRoute = '/og/docs';

/**
 * The assumed deployment origin for the docs site. Overridable through
 * `NEXT_PUBLIC_SITE_URL` (canonical and hreflang URLs resolve against it);
 * the GitHub Pages URL stays the fallback until a real domain exists.
 */
export const siteUrl = process.env.NEXT_PUBLIC_SITE_URL ?? 'https://agore-dev.github.io/agore-skill';

export const gitConfig = {
  user: 'agore-dev',
  repo: 'agore-skill',
  branch: 'main',
};

// Works today on a private, untagged repository. Once the repository is
// public and has a tagged release, switch to
// 'go install github.com/agore-dev/agore-skill/cmd/agore-skill@latest'.
export const installCommand =
  'git clone https://github.com/agore-dev/agore-skill && cd agore-skill && go build -o bin/agore-skill ./cmd/agore-skill && export PATH="$PWD/bin:$PATH"';

// `i18n` keeps OG image URLs locale-aware: `/og/docs/en/...` and `/og/docs/zh/...`.
const getImageUrl = createGetUrl(docsImageRoute, i18n);

export function getPageImageUrl(page: { slugs: string[]; locale?: string }) {
  const segments = [...page.slugs, 'image.png'];

  return { segments, url: getImageUrl(segments, page.locale) };
}
