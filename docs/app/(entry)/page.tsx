import Link from 'next/link';
import type { Metadata } from 'next';
import { ChevronRight } from 'lucide-react';
import { AgoreIcon } from '@/components/ui/agore-mark';
import { DotPattern } from '@/components/ui/dot-pattern';
import { cn } from '@/lib/utils';

export const metadata: Metadata = {
  title: 'agore-skill — Ship Agent Skills like software',
  description:
    'One CLI for the Agent Skill lifecycle: init, scaffold, inspect, lint, evaluate, and release with independent git tags. Choose your documentation language.',
  alternates: {
    canonical: '/',
    languages: {
      en: '/en',
      zh: '/zh',
      'x-default': '/',
    },
  },
};

const locales = [
  {
    lang: 'en',
    name: 'English',
    nativeName: 'English',
    description:
      'Init, scaffold, inspect, lint, evaluate, and release Agent Skills with independent git tags and an untouched SKILL.md.',
    cta: 'Read the docs',
  },
  {
    lang: 'zh',
    name: 'Chinese',
    nativeName: '简体中文',
    description:
      '一个 CLI 覆盖 Agent Skill 的初始化、脚手架、上下文检查、Lint、评测透传与独立 Git Tag 发布，全程不改写 SKILL.md。',
    cta: '阅读文档',
  },
];

export default function LanguageChooserPage() {
  return (
    <main className="relative flex flex-1 flex-col items-center justify-center px-6 py-24">
      <DotPattern className="[mask-image:radial-gradient(420px_circle_at_center,white,transparent)]" />
      <div className="relative z-10 flex w-full max-w-3xl flex-col items-center gap-10 text-center">
        <div className="flex flex-col items-center gap-4">
          <h1 className="inline-flex items-center gap-3">
            <AgoreIcon className="size-9" />
            <span className="inline-flex items-center gap-3">
              <span className="text-3xl leading-none font-semibold tracking-[-0.045em] -translate-y-px md:text-4xl">
                agore
              </span>
              <span aria-hidden className="h-5 w-px bg-foreground/20" />
              <span className="text-sm leading-none font-bold tracking-[0.2em] text-brand-mint translate-y-px md:text-base">
                SKILL
              </span>
            </span>
          </h1>
          <p className="max-w-xl text-balance text-muted-foreground">
            Ship Agent Skills like software. Choose a documentation language
            below — every URL keeps its locale prefix so links stay shareable.
          </p>
        </div>
        <div className="grid w-full gap-4 sm:grid-cols-2">
          {locales.map((locale) => (
            <Link
              key={locale.lang}
              href={`/${locale.lang}`}
              hrefLang={locale.lang}
              className={cn(
                'group flex flex-col items-start gap-3 rounded-xl border bg-background p-5 text-start shadow-sm transition-colors',
                'hover:border-foreground/20 hover:bg-accent',
              )}
            >
              <div className="flex w-full items-center justify-between">
                <span className="text-lg font-semibold">{locale.nativeName}</span>
                <span className="rounded-md border px-2 py-0.5 font-mono text-xs text-muted-foreground">
                  /{locale.lang}
                </span>
              </div>
              <p className="text-sm text-muted-foreground">{locale.description}</p>
              <span className="mt-1 inline-flex items-center gap-1 text-sm font-medium text-primary">
                {locale.cta}
                <ChevronRight className="size-4 transition-transform group-hover:translate-x-0.5" />
              </span>
            </Link>
          ))}
        </div>
        <div className="flex flex-wrap items-center justify-center gap-4 text-sm text-muted-foreground">
          <a
            href="https://github.com/agore-dev/agore-skill"
            target="_blank"
            rel="noreferrer"
            className="hover:text-foreground"
          >
            GitHub ↗
          </a>
          <span aria-hidden>·</span>
          <a
            href="https://agore.dev/en"
            target="_blank"
            rel="noreferrer"
            className="hover:text-foreground"
          >
            agore.dev ↗
          </a>
          <span aria-hidden>·</span>
          <a
            href="https://eval.agore.dev/en"
            target="_blank"
            rel="noreferrer"
            className="hover:text-foreground"
          >
            agore-eval ↗
          </a>
        </div>
      </div>
    </main>
  );
}
