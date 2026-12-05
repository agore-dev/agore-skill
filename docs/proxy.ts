import { NextRequest, NextResponse } from 'next/server';
import { isMarkdownPreferred, rewritePath } from 'fumadocs-core/negotiation';

// Keep in sync with lib/i18n.ts. One rewriter per locale — the current
// path-to-regexp rejects inline regex groups like `/:lang(en|zh)`.
const rewriters = ['en', 'zh'].map((lang) =>
  rewritePath(`/${lang}/docs{/*path}`, `/llms.mdx/${lang}/docs{/*path}.md`),
);

export default function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  // files like `/en/docs/page.md` are served by the rewrites of the Next.js config
  const result =
    isMarkdownPreferred(request) &&
    !/\.(md|txt)$/.test(pathname) &&
    rewriters.reduce<string | false>(
      (acc, { rewrite }) => acc || rewrite(pathname),
      false,
    );

  if (result) {
    return NextResponse.rewrite(new URL(result, request.nextUrl), {
      // this URL has two representations, selected by `Accept`
      headers: { Vary: 'Accept' },
    });
  }

  return NextResponse.next();
}
