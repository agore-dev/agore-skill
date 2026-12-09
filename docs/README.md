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
pnpm build     # static export: `next build` + postbuild markdown copy -> `out/`
pnpm types:check
pnpm verify    # full local check against out/ (no network)
pnpm verify:live  # 15-URL live sample after a deploy
```

`pnpm build` produces a fully static site in `out/` (`output: 'export'`),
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
  static index at build time (`out/api/search`) and the browser downloads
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
| `app/(entry)/`                | The language chooser at `/`                                             |
| `app/[lang]/(home)/`          | The landing page (per-locale copy in a strings dictionary)              |
| `app/[lang]/docs/`            | The docs layout and catch-all page                                      |
| `lib/i18n.ts`                 | Locale list, `parser: 'dir'`, `hideLocale: 'never'`                      |
| `lib/source.ts`               | Content source wiring (`loader()` + i18n)                                |
| `lib/layout.shared.tsx`       | Nav options and the global UI translation strings                        |
| `components/`                 | shadcn/ui and Magic UI components (`components/ui/`)                     |
| `app/api/search/route.ts`     | Search API, pre-rendered to a static index (`staticGET`) at build time   |
| `scripts/postbuild-export.mjs`| Postbuild: copies `out/llms.mdx/<lang>/**` to `out/<lang>/**.md` URLs    |

## Shared UI registry (v2)

The header, footer and brand mark come from the Agore shadcn registry; the
tokens come from its published CSS artifact. Nothing here is an npm package:
the registry copies source into this repository, so the lock and CI are the
only version control.

| Item            | v2 URL                                     | Local file                        |
| --------------- | ------------------------------------------ | --------------------------------- |
| `agore-header`  | `https://agore.dev/r/v2/agore-header.json` | `components/agore-header.tsx`     |
| `agore-footer`  | `https://agore.dev/r/v2/agore-footer.json` | `components/agore-footer.tsx`     |
| `agore-mark`    | `https://agore.dev/r/v2/agore-mark.json`   | `components/ui/agore-mark.tsx`    |
| tokens          | `https://agore.dev/tokens/v2.css`          | `brand/agore-tokens-v2.css`       |

The site binding for the header (nav items, GitHub, language and theme
controls) is `components/site-header.tsx`; the registry component stays free of
route and i18n knowledge.

`registry.lock.json` records the item URLs and the SHA-256 of every installed
file plus the token CSS. `scripts/registry-install.mjs` and
`scripts/registry-check.mjs` are vendored from `agore.dev` and never contact
`ui.shadcn.com`:

```bash
pnpm registry:install                 # rewrite files from the locked URLs
pnpm registry:check                   # CI: upstream, lock and local must agree
```

`brand/agore-tokens-v2.css` is imported first in `app/global.css`. It ships the
`--agore-*` namespace plus the hub's core palette; the site's own `:root` and
`.dark` rules follow the import, so `--primary`, `--background` and every other
core token stay owned by this site. `--primary` resolves to
`var(--brand-mint-ink)` (#0b6b4b); the registry never wins over it.

`app/sitemap.ts` and `app/robots.ts` are static metadata routes built from the
Fumadocs source loader, so the sitemap covers both landing pages and every docs
URL. The bare root is left out on purpose: Cloudflare Pages redirects `/` to
`/en`, and a sitemap must only list URLs that answer 200.

`scripts/verify-site.mjs` has three modes:

- **local full** (default, the merge gate): every sitemap URL, its `.md` twin,
  canonical uniqueness, en/zh/x-default hreflang, every internal link and
  every `llms.txt` link, read from `out/` with no network;
- **live sample** (`--base https://skill.agore.dev`): 15 fixed URLs, two at a
  time, 8s timeout, one retry — the only check that runs after a deploy;
- **live full** (`--base ... --full`): the whole site with an explicit
  `agore-health/1.0` User-Agent, kept for the hub's weekly health workflow and
  never used as a deploy gate.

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
