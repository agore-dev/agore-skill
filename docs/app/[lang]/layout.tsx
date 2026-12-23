import { RootProvider } from 'fumadocs-ui/provider/next';
import { i18nProvider } from 'fumadocs-ui/i18n';
import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
import '@fontsource/noto-serif/700.css';
import '@fontsource/noto-serif-sc/700.css';
import '../global.css';
import type { Metadata } from 'next';
import { appName, siteUrl } from '@/lib/shared';
import { translations } from '@/lib/layout.shared';
import { AgoreSearchDialog } from '@/components/docs/search-dialog';

export const metadata: Metadata = {
  // The assumed deployment origin for the docs site; overridable through
  // NEXT_PUBLIC_SITE_URL. Canonical and hreflang URLs resolve against it.
  metadataBase: new URL(siteUrl),
  title: {
    default: 'agore-skill — Agent Skill lifecycle manager',
    template: '%s — agore-skill',
  },
  description:
    'agore-skill initializes, scaffolds, inspects, lints, fixes and releases Agent Skills. Versioning is driven by independent git tags; release never modifies SKILL.md, while lint --fix repairs common issues atomically.',
  applicationName: appName,
  keywords: ['agent skills', 'SKILL.md', 'CLI', 'lint', 'release', 'Diátaxis'],
};

export default async function Layout({ params, children }: LayoutProps<'/[lang]'>) {
  const { lang } = await params;

  return (
    <html lang={lang} suppressHydrationWarning>
      <body className="flex flex-col min-h-screen">
        <RootProvider
          i18n={i18nProvider(translations, lang)}
          search={{ SearchDialog: AgoreSearchDialog, options: { type: 'static' } }}
        >
          {children}
        </RootProvider>
      </body>
    </html>
  );
}
