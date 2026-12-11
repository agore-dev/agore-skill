import { createGetUrl } from 'fumadocs-core/source';
import { i18n } from './i18n';

export const appName = 'agore-skill';
export const appTagline = 'Ship Agent Skills like software';
export const docsRoute = '/docs';
export const docsImageRoute = '/og/docs';

/**
 * The deployment origin of the docs site. Overridable through
 * `NEXT_PUBLIC_SITE_URL` (canonical and hreflang URLs resolve against it).
 */
export const siteUrl = process.env.NEXT_PUBLIC_SITE_URL ?? 'https://skill.agore.dev';

export const gitConfig = {
  user: 'agore-dev',
  repo: 'agore-skill',
  branch: 'main',
};

// Installed from the Homebrew tap (agore-dev/homebrew-tap). Building from
// source with mise stays the contributor path; see the installation tutorial.
export const installCommand = 'brew install agore-dev/tap/agore-skill';

// `i18n` keeps OG image URLs locale-aware: `/og/docs/en/...` and `/og/docs/zh/...`.
const getImageUrl = createGetUrl(docsImageRoute, i18n);

export function getPageImageUrl(page: { slugs: string[]; locale?: string }) {
  const segments = [...page.slugs, 'image.png'];

  return { segments, url: getImageUrl(segments, page.locale) };
}
