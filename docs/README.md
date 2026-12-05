# agore-skill documentation site

The documentation site for [agore-skill](https://github.com/agore-dev/agore-skill),
built with [Fumadocs](https://fumadocs.dev) (Next.js App Router), Tailwind CSS
v4, shadcn/ui and Magic UI components. Content is bilingual (`en` and `zh`,
both with explicit URL prefixes) and organized as **two audiences × the
Diátaxis four quadrants**:

- **User docs** — for people using the CLI on their skills.
- **Contributor docs** — for people developing the CLI, CI, docs and
  releases.

Each section contains `tutorials/`, `how-to-guides/`, `reference/` and
`explanation/`. The two sections are Fumadocs **root folders** and render as
the docs sidebar's top-level switcher. The root `/` is a language chooser;
every content URL carries its locale (`/en/...`, `/zh/...`).

## Commands

```bash
pnpm install   # install dependencies
pnpm dev       # development server at http://localhost:3000
pnpm build     # production build (also type-checks via next build)
pnpm start     # serve the production build
pnpm types:check
```

## Where things live

| Path                          | Description                                                            |
| ----------------------------- | ------------------------------------------------------------------------ |
| `content/docs/en/`, `content/docs/zh/` | MDX content, mirrored per locale (identical file paths)         |
| `content/docs/{en,zh}/index.mdx`       | The docs hub (how to choose User vs Contributor × quadrants)    |
| `content/docs/{en,zh}/user/`           | User docs root folder (`meta.json` with `"root": true`)         |
| `content/docs/{en,zh}/contributor/`    | Contributor docs root folder                                     |
| `app/(entry)/`                | The language chooser at `/`                                             |
| `app/[lang]/(home)/`          | The landing page (per-locale copy in a strings dictionary)              |
| `app/[lang]/docs/`            | The docs layout and catch-all page                                      |
| `lib/i18n.ts`                 | Locale list, `parser: 'dir'`, `hideLocale: 'never'`                      |
| `lib/source.ts`               | Content source wiring (`loader()` + i18n)                                |
| `lib/layout.shared.tsx`       | Nav options and the global UI translation strings                        |
| `components/`                 | shadcn/ui and Magic UI components (`components/ui/`)                     |

## Conventions

- One page, one Diátaxis type; the audience decides the section, the type
  decides the quadrant. The `.agents/skills/diataxis` skill (at the
  repository root) documents the methodology applied across `content/`.
- Reference pages state facts only, verified against the CLI implementation
  (`internal/`, `cmd/`) in the parent repository; identifiers, flags, rule
  IDs and messages are quoted verbatim.
- `zh/` is a structural mirror of `en/` (same paths, same `meta.json`
  structure). Pages not yet translated keep the English text as a
  placeholder; see Contributor docs → How to translate the docs.
- Cross-page links in MDX use relative file paths (`../reference/cli.mdx`);
  they resolve inside the reader's locale automatically.
