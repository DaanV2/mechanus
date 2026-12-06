// Prepares what the site needs from the rest of the repo before `dev` and `build`:
//  - static/_docs/assets and static/_docs/examples: the pictures and example files of docs/
//  - static/schema.json: the config schema, generated from the server (kept when it exists
//    and `--force` isn't given, so `npm run dev` doesn't rebuild the server every time)
import { cpSync, existsSync, mkdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { generateSchema } from './schema.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const docs = path.resolve(root, '..');
const out = path.join(root, 'static', '_docs');

rmSync(out, { recursive: true, force: true });
mkdirSync(out, { recursive: true });
for (const dir of ['assets', 'examples']) {
  cpSync(path.join(docs, dir), path.join(out, dir), { recursive: true });
}

const schema = path.join(root, 'static', 'schema.json');
if (!existsSync(schema) || process.argv.includes('--force')) {
  generateSchema(schema);
}
