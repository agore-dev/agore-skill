import { createMDX } from 'fumadocs-mdx/next';

const withMDX = createMDX();

/** @type {import('next').NextConfig} */
const config = {
  reactStrictMode: true,
  // Static export so the docs site can deploy to Cloudflare Pages (or any
  // static host) with no server runtime. The `out/` directory is the deploy
  // artifact. Keep in sync with scripts/postbuild-export.mjs, which restores
  // the markdown URLs that the removed `rewrites()` and `proxy.ts` used to
  // serve at runtime.
  output: 'export',
};

export default withMDX(config);
