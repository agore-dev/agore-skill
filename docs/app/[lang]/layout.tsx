import { RootProvider } from 'fumadocs-ui/provider/next';
import { i18nProvider } from 'fumadocs-ui/i18n';
import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
import '@fontsource/playfair-display/400.css';
import '@fontsource/playfair-display/600.css';
import '@fontsource/playfair-display/700.css';
import '@fontsource/noto-serif-sc/400.css';
import '@fontsource/noto-serif-sc/600.css';
import '@fontsource/noto-serif-sc/700.css';
import '@fontsource/noto-sans-sc/400.css';
import '@fontsource/noto-sans-sc/500.css';
import '@fontsource/noto-sans-sc/600.css';
import '../global.css';
import type { Metadata, Viewport } from 'next';
import { appName, siteUrl } from '@/lib/shared';
import { translations } from '@/lib/layout.shared';
import { AgoreSearchDialog } from '@/components/docs/search-dialog';

export const metadata: Metadata = {
  // The assumed deployment origin for the docs site; overridable through
  // NEXT_PUBLIC_SITE_URL. Canonical and hreflang URLs resolve against it.
  metadataBase: new URL(siteUrl),
  title: {
    default: 'Agore Skill — Agent Skill lifecycle manager',
    template: '%s — Agore Skill',
  },
  description:
    'Agore Skill initializes, scaffolds, inspects, lints, fixes and releases Agent Skills. Versioning is driven by independent git tags; release never modifies SKILL.md, while lint --fix repairs common issues atomically.',
  applicationName: appName,
  keywords: ['agent skills', 'SKILL.md', 'CLI', 'lint', 'release', 'Diátaxis'],
};

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  colorScheme: 'light dark',
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: '#f7f7f2' },
    { media: '(prefers-color-scheme: dark)', color: '#111318' },
  ],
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
