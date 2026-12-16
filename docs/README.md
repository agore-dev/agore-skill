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
the docs sidebar's top-level switcher. The bare root `/` redirects to `/en` via `public/_redirects` and
`public/index.html`; every content URL carries its locale (`/en/...`, `/zh/...`).

## Commands

```bash
pnpm install   # install dependencies
pnpm dev       # development server at http://localhost:3000
pnpm build     # static export: `next build` + postbuild markdown copy -> `out/`
pnpm types:check
pnpm verify    # full local check against out/ (no network; the only gate)
```

`pnpm build` runs `next build` + `scripts/postbuild-export.mjs` and produces a fully static site in `out/` (`output: 'export'`),
with no server runtime. This also means `pnpm start` (the Node server) is
not applicable anymore — serve `out/` with any static file server instead,
e.g. `python3 -m http.server -d out` or `npx wrangler pages deploy out`.

## Deploy to Cloudflare Pages

The site deploys to [Cloudflare Pages](https://developers.cloudflare.com/pages/)
as a static site with no server runtime. In the Pages wizard:

| Setting            | Value                                |
| ------------------ | ------------------------------------ |
| Project name       | `agore-skill` (must match the CNAME) |
| Production branch  | `main`                               |
| Preset             | Next.js (Static HTML Export)         |
| Build command      | `pnpm build`                         |
| Build output dir   | `out`                                |
| Root directory     | `docs` (advanced settings)           |
| Env `NODE_VERSION` | `24` (also pinned in `docs/.nvmrc`)  |
| Env `PNPM_VERSION` | `10.32.1`                            |

Notes:

- Replace the preset's default build command (`npx next build`) with
  `pnpm build`: the package script also runs `scripts/postbuild-export.mjs`,
  which publishes the LLM-friendly markdown copies at `/en/docs/**.md` and
  `/zh/docs/**.md` (previously served by runtime rewrites + middleware,
  which a static export cannot have).
- Search is fully client-side: the search API route is pre-rendered to a
  static index at build time (`/api/search`) and the browser downloads
  and queries it (`staticClient`).
- Manual upload alternative (same build settings apply locally):

  ```bash
  pnpm install --frozen-lockfile && pnpm build
  npx wrangler pages deploy out --project-name agore-dev --branch main
  ```

## Where things live

| Path                          | Description                                                            |
| ----------------------------- | ------------------------------------------------------------------------ |
| `content/docs/en/`, `content/docs/zh/` | MDX content, mirrored per locale (identical file paths)         |
| `content/docs/{en,zh}/index.mdx`       | The docs hub (how to choose User vs Contributor × quadrants)    |
| `content/docs/{en,zh}/user/`           | User docs root folder (`meta.json` with `"root": true`)         |
| `content/docs/{en,zh}/contributor/`    | Contributor docs root folder                                     |
| `app/[lang]/(home)/`          | The landing page (per-locale copy in a strings dictionary)              |
| `app/[lang]/docs/`            | The docs layout and catch-all page                                      |
| `lib/i18n.ts`                 | Locale list, `parser: 'dir'`, `hideLocale: 'never'`                      |
| `lib/source.ts`               | Content source wiring (`loader()` + i18n)                                |
| `lib/layout.shared.tsx`       | Nav options and the global UI translation strings                        |
| `components/`                 | shared `components/agore/*`, ui and Magic UI helpers                    |
| `app/api/search/route.ts`     | Search API, pre-rendered to a static index (`staticGET`) at build time   |
| `scripts/postbuild-export.mjs`| Postbuild: copies `out/llms.mdx/<lang>/**` to `out/<lang>/**.md` URLs    |

## Shared UI and tokens

The header, footer, mark, Mermaid renderer and live terminal come from the
native Agore shadcn registry. `components.json` registers
`@agore` (`https://agore.dev/r/{name}.json`), and the copied sources live in
`components/agore/` plus `styles/agore-tokens.css`.

```bash
pnpm dlx shadcn@latest add @agore/agore-shell --overwrite
```

CI and `pnpm verify` are completely offline. `app/global.css` imports
`styles/agore-tokens.css` and only overrides the site accent (mint,
`--brand-mint-ink` in light mode). `components/home-header.tsx` binds the
shared `AgoreHeader` props for the landing page; docs pages use Fumadocs
`DocsLayout`.

`scripts/verify-site.mjs` checks the local `out/` export: sitemap pages,
`{url}.md` twins, canonical uniqueness, `en`/`zh`/`x-default` hreflang,
internal `href`/`src` targets and `llms.txt` links. Live coverage belongs to
the hub's scheduled health workflow.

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
