import { createMDX } from 'fumadocs-mdx/next';

const withMDX = createMDX();

/** @type {import('next').NextConfig} */
const config = {
  reactStrictMode: true,
  async rewrites() {
    // Keep in sync with lib/i18n.ts — the config file is plain JS and cannot
    // import the TypeScript module. Per-locale pairs instead of an inline
    // regex group, which the current path-to-regexp rejects.
    const rewrites = [];
    for (const lang of ['en', 'zh']) {
      rewrites.push(
        {
          source: `/${lang}/docs/:path*.md`,
          destination: `/llms.mdx/${lang}/docs/:path*.md`,
        },
        {
          source: `/${lang}/docs/:path*.txt`,
          destination: `/llms.mdx/${lang}/docs/:path*.txt`,
        },
      );
    }
    return rewrites;
  },
};

export default withMDX(config);
