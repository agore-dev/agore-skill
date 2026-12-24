import type { MetadataRoute } from 'next';
import { i18n } from '@/lib/i18n';
import { siteUrl } from '@/lib/shared';
import { source } from '@/lib/source';

// `output: 'export'` has no server runtime; emit one static sitemap at build.
export const dynamic = 'force-static';

/**
 * Every indexable URL: both landing pages and all documentation pages.
 * The bare root is deliberately absent: Cloudflare Pages redirects `/` to
 * `/en` through `public/_redirects`, and `sitemap.xml` must only list URLs
 * that answer 200. URLs come from the source loader, so a new MDX file joins
 * the sitemap without touching this file.
 */
export default function sitemap(): MetadataRoute.Sitemap {
  const urls = new Set<string>();

  for (const lang of i18n.languages) {
    urls.add(`${siteUrl}/${lang}`);
    // Feature pages live outside the MDX source tree; keep them indexable.
    urls.add(`${siteUrl}/${lang}/lint`);
    urls.add(`${siteUrl}/${lang}/release`);
    urls.add(`${siteUrl}/${lang}/quickstart`);

    for (const page of source.getPages(lang)) {
      urls.add(new URL(page.url, siteUrl).toString());
    }
  }

  return [...urls].map((url) => ({
    url,
    changeFrequency: url.includes('/docs/') ? 'weekly' : 'monthly',
    priority: url.endsWith('/docs') || url.includes('/docs/') ? 0.7 : 1,
  }));
}
