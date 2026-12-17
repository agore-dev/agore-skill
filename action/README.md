# agore-skill GitHub Action

Node 24 action that downloads a checksum-verified `agore-skill` release and runs a lifecycle command in the consumer workspace. The public interface is declared in the repository root [`action.yml`](../action.yml).

## Local development

```sh
pnpm --dir action install --frozen-lockfile
pnpm --dir action test          # unit and HTTP integration tests
pnpm --dir action build         # regenerate action/dist/index.cjs
pnpm --dir action check         # verify the bundle is current and run tests
```

`action/dist/index.cjs` is the committed esbuild bundle run by GitHub Actions. Rebuild it whenever `action/src/` or dependencies change; `pnpm --dir action check` fails when the committed bundle and source drift apart.
