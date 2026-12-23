import { source } from '@/lib/source';
import { DocsLayout } from 'fumadocs-ui/layouts/docs';
import { baseOptions } from '@/lib/layout.shared';
import { agoreSidebarSlot } from '@/components/docs/accessible-sidebar';

export default async function Layout({
  params,
  children,
}: {
  params: Promise<{ lang: string }>;
  children: React.ReactNode;
}) {
  const { lang } = await params;

  const options = baseOptions(lang);
  return (
    <DocsLayout
      tree={source.getPageTree(lang)}
      {...options}
      slots={{ ...options.slots, sidebar: agoreSidebarSlot }}
    >
      {children}
    </DocsLayout>
  );
}
