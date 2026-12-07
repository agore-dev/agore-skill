# Support

Ways to get help with `agore-skill`, roughly in the order you should try them.

## Documentation

The [documentation site](docs/README.md) is bilingual and organized as two audiences (User, Contributor) × the Diátaxis four quadrants:

- **English**: [`docs/content/docs/en/`](docs/content/docs/en/index.mdx) — served at the `/en` URL prefix.
- **Chinese (简体中文)**: [`docs/content/docs/zh/`](docs/content/docs/zh/index.mdx) — served at the `/zh` URL prefix.

Good starting points:

- Install and build the CLI: [User → Tutorials](docs/content/docs/en/user/tutorials/installation.mdx)
- Your first skill end-to-end: [User → Tutorials](docs/content/docs/en/user/tutorials/first-skill.mdx)
- CLI, flags, lint rules, release format and JSON schemas: [User → Reference](docs/content/docs/en/user/reference/index.mdx)
- Setting up to work on this repository: [Contributor → Tutorials](docs/content/docs/en/contributor/tutorials/development-setup.mdx)

## Issues

Open a [GitHub Issue](https://github.com/agore-dev/agore-skill/issues) using the appropriate template:

- **Bug report** (`.github/ISSUE_TEMPLATE/bug_report.yml`) for broken behavior.
- **Feature request** (`.github/ISSUE_TEMPLATE/feature_request.yml`) for proposals.

Discussions and Q&A happen through issues as well while the repository is private; a separate Discussions space is considered for when the repository becomes public.

## Security

Do **not** file security vulnerabilities as public issues. Follow the private-reporting process in [SECURITY.md](SECURITY.md) via GitHub Security Advisories.

## What to include in a bug report

- **Version**: the `main` commit SHA you built from (`git rev-parse HEAD`), since the project has no releases yet.
- **Environment**: OS, CPU architecture, how you installed the CLI (mise build), and versions of `mise`, Go and Node if relevant.
- **Reproduction**: the exact commands you ran, in order, starting from an empty directory if possible (a temp directory is ideal).
- **Repository shape**: relevant parts of `agore.yaml` and the skill layout (which paths, how many skills, single-skill root or monorepo).
- **Expected vs. actual**: what you expected to happen and what happened, including the exact output or, where it is short, a paste of it.
- **Sample content**: the smallest `SKILL.md` or reference file that shows the problem, with all secrets and private paths redacted. Never paste real credentials — `SKILL.md` content gets bundled and distributed.
- **Docs problems**: the page path (e.g. `docs/content/docs/en/user/reference/lint.mdx`), the paragraph, and which locale you were reading.

## Commercial support

None is offered at this time.

---

Copyright 2026 Agore. Licensed under [Apache-2.0](LICENSE).
