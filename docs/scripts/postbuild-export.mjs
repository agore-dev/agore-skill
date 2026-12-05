/**
 * Postbuild step for the static export (`output: 'export'` in next.config.mjs).
 *
 * With static hosting, the runtime `rewrites()` in next.config.mjs and the
 * `proxy.ts` middleware (both removed for the export) used to serve the
 * LLM-friendly markdown URLs from the `/llms.mdx/**` route:
 *
 *   /en/docs/some-page.md  ->  /llms.mdx/en/docs/some-page.md
 *
 * This script restores those URLs as plain files: every markdown file that
 * the pre-rendered `/llms.mdx/<lang>/docs/**` route produced is copied to the
 * corresponding path under `out/<lang>/docs/**`, so `/en/docs/<page>.md` and
 * `/zh/docs/<page>.md` resolve on any static file server (Cloudflare Pages
 * included).
 *
 * What is intentionally NOT reproduced: the Accept-header negotiation of the
 * old middleware, where an extensionless URL served markdown to clients that
 * asked for `text/markdown`. Static hosts cannot vary the response by
 * `Accept`; such clients should append `.md` to the page URL instead.
 */
import { cp } from 'node:fs/promises';
import path from 'node:path';

const outDir = path.resolve(import.meta.dirname, '..', 'out');
const languages = ['en', 'zh'];

await Promise.all(
  languages.map(async (lang) => {
    // Destination directories may already exist (the HTML export creates
    // out/<lang>), so recursive copy with force is the right mode.
    await cp(path.join(outDir, 'llms.mdx', lang), path.join(outDir, lang), {
      recursive: true,
      force: true,
    });
    console.log(`postbuild-export: copied out/llms.mdx/${lang}/** -> out/${lang}/**`);
  }),
);
