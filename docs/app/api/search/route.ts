import { source } from '@/lib/source';
import { createFromSource } from 'fumadocs-core/search/server';

const server = createFromSource(source);

// Static export (`output: 'export'`): the dynamic search API (`GET`) cannot
// run at request time, so the route is pre-rendered with `staticGET`, which
// exports the full search index at build time. The browser downloads this
// JSON and searches it client-side via `staticClient` (search.type: 'static'
// in the RootProvider). See also the `.md` note in next.config.mjs.
export const revalidate = false;
export const { staticGET: GET } = server;
