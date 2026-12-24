import { AgoreFooter } from '@/components/agore/agore-footer';

/**
 * Site footer shared by the landing page and the three feature pages
 * (Lint / Release / Quickstart). Contributing docs live in the repository
 * now, so the Contributing link points at CONTRIBUTING.md on GitHub.
 */
export function SiteFooter({ lang }: { lang: string }) {
  const zh = lang === 'zh';
  return (
    <AgoreFooter
      productName="agore-skill"
      productLabel="SKILL"
      homeHref={`/${lang}`}
      homeLabel={zh ? 'Agore 首页' : 'Agore home'}
      tagline={
        zh
          ? '像发布软件一样发布 Agent Skills'
          : 'Ship Agent Skills like software'
      }
      note="Apache-2.0"
      columns={[
        {
          title: zh ? '参考' : 'Reference',
          links: [
            { label: zh ? '快速开始' : 'Quickstart', href: `/${lang}/quickstart` },
            { label: 'Lint', href: `/${lang}/lint` },
            { label: 'Release', href: `/${lang}/release` },
            { label: zh ? '参考' : 'Reference', href: `/${lang}/docs` },
          ],
        },
        {
          title: zh ? '生态' : 'Ecosystem',
          links: [
            {
              label: 'GitHub',
              href: 'https://github.com/agore-dev/agore-skill',
              external: true,
            },
            { label: 'agore.dev', href: `https://agore.dev/${lang}`, external: true },
            { label: 'Agore Eval', href: `https://eval.agore.dev/${lang}`, external: true },
            {
              label: zh ? '参与贡献' : 'Contributing',
              href: 'https://github.com/agore-dev/agore-skill/blob/main/CONTRIBUTING.md',
              external: true,
            },
          ],
        },
      ]}
    />
  );
}
