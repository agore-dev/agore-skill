import { defineI18n } from 'fumadocs-core/i18n';

/**
 * Both locales are explicit in every URL (`/en/...`, `/zh/...`).
 *
 * `hideLocale` stays `'never'` so there is no hidden default locale: the root
 * `/` redirects to `/en` through `public/_redirects` and `public/index.html`,
 * and the middleware that normally rewrites prefix-less requests is not needed.
 *
 * `parser: 'dir'` groups the content by language folders:
 * `content/docs/en/...` and `content/docs/zh/...` with identical structures.
 */
export const i18n = defineI18n({
  defaultLanguage: 'en',
  languages: ['en', 'zh'],
  hideLocale: 'never',
  parser: 'dir',
});

export type Language = (typeof i18n.languages)[number];
