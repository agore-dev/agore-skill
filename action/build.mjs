import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import * as esbuild from 'esbuild';

const actionDir = path.dirname(fileURLToPath(import.meta.url));
const entryPoint = path.join(actionDir, 'src', 'index.js');
const outfile = path.join(actionDir, 'dist', 'index.cjs');
const check = process.argv.includes('--check');

const result = await esbuild.build({
  entryPoints: [entryPoint],
  outfile,
  bundle: true,
  platform: 'node',
  target: 'node24',
  format: 'cjs',
  legalComments: 'none',
  logLevel: 'info',
  write: !check,
});

if (check) {
  let current = '';
  try {
    current = readFileSync(outfile, 'utf8');
  } catch {
    console.error('action/dist/index.cjs is missing; run `pnpm --dir action build`');
    process.exit(1);
  }
  const generated = result.outputFiles?.[0]?.text ?? '';
  if (current !== generated) {
    console.error('action/dist/index.cjs is out of date; run `pnpm --dir action build`');
    process.exit(1);
  }
  console.log('action/dist/index.cjs is up to date');
}
