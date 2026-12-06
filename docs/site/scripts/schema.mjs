// Generates static/schema.json with `mechanus config schema`, from the server in this repo.
import { spawnSync } from 'node:child_process';
import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const server = path.resolve(root, '..', '..', 'server');

export function generateSchema(target = path.join(root, 'static', 'schema.json')) {
  const id = process.env.SCHEMA_URL ?? 'https://daanv2.github.io/mechanus/schema.json';
  const result = spawnSync('go', ['run', '.', 'config', 'schema', '--id', id], {
    cwd: server,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024
  });

  if (result.error || result.status !== 0) {
    throw new Error(
      `couldn't generate the config schema (is Go installed?): ${result.error ?? result.stderr}`
    );
  }

  JSON.parse(result.stdout); // never publish something that isn't JSON
  mkdirSync(path.dirname(target), { recursive: true });
  writeFileSync(target, result.stdout);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  generateSchema();
}
