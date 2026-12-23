import { source } from '@/lib/source';
import {
  DocsBody,
  DocsDescription,
  DocsPage,
  DocsTitle,
  MarkdownCopyButton,
} from 'fumadocs-ui/layouts/docs/page';
import { AgoreViewOptionsPopover } from '@/components/docs/view-options-popover';
import { notFound } from 'next/navigation';
import defaultMdxComponents from 'fumadocs-ui/mdx';
import { getMDXComponents } from '@/components/mdx';
import type { MDXComponents } from 'mdx/types';
import type { Metadata } from 'next';
import { createRelativeLink } from 'fumadocs-ui/mdx';
import { getPageImageUrl, gitConfig } from '@/lib/shared';

export default async function Page(props: {
  params: Promise<{ lang: string; slug?: string[] }>;
}) {
  const params = await props.params;
  const page = source.getPage(params.slug, params.lang);
  if (!page) notFound();

  const MDX = page.data.body;
  const markdownUrl = `${page.url}.md`;

  return (
    <DocsPage toc={page.data.toc} full={page.data.full}>
      <DocsTitle>{page.data.title}</DocsTitle>
      <DocsDescription className="mb-0">{page.data.description}</DocsDescription>
      <div className="flex flex-row gap-2 items-center border-b pb-6">
        <MarkdownCopyButton markdownUrl={markdownUrl} className="rounded-none" />
        <AgoreViewOptionsPopover
          markdownUrl={markdownUrl}
          githubUrl={`https://github.com/${gitConfig.user}/${gitConfig.repo}/blob/${gitConfig.branch}/docs/content/docs/${encodeURI(page.path)}`}
        />
      </div>
      <DocsBody>
        <MDX
          components={
            {
              ...getMDXComponents({
                // this allows you to link to other pages with relative file paths
                a: createRelativeLink(source, page),
              }),
              // `Card` takes its target as a prop instead of an `<a>`, so it
              // needs its own resolution to stay locale-aware.
              Card: (cardProps: React.ComponentProps<typeof defaultMdxComponents.Card>) => (
                <defaultMdxComponents.Card
                  {...cardProps}
                  href={cardProps.href ? source.resolveHref(cardProps.href, page) : cardProps.href}
                />
              ),
            } satisfies MDXComponents
          }
        />
      </DocsBody>
    </DocsPage>
  );
}

export function generateStaticParams() {
  return source.generateParams();
}

export async function generateMetadata(props: {
  params: Promise<{ lang: string; slug?: string[] }>;
}): Promise<Metadata> {
  const params = await props.params;
  const page = source.getPage(params.slug, params.lang);
  if (!page) notFound();

  // `/en/...` and `/zh/...` mirror each other structurally, so the hreflang
  // alternates only swap the locale prefix of the current URL.
  const docPath = page.url.replace(/^\/(en|zh)/, '');
  const enUrl = `/en${docPath}`;
  const zhUrl = `/zh${docPath}`;

  return {
    title: page.data.title,
    description: page.data.description,
    alternates: {
      canonical: page.url,
      languages: {
        en: enUrl,
        zh: zhUrl,
        'x-default': enUrl,
      },
    },
    openGraph: {
      images: getPageImageUrl(page).url,
    },
  };
}
