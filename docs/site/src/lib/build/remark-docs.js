// Remark plugin that makes the Markdown of docs/ work as site pages: links between pages
// become routes, links to anything else in the repo become GitHub links, and a link that
// resolves to nothing fails the build.
import { existsSync, statSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { visit } from 'unist-util-visit';
import { sourceRoutes } from '../nav.js';
import { site } from '../site.js';

const docsRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../..');
const repoRoot = path.resolve(docsRoot, '..');
const routes = sourceRoutes();

const external = /^([a-z][a-z0-9+.-]*:|\/\/)/i;

/**
 * Rewrite one link or image target found in the Markdown file `from`.
 * @param {string} url
 * @param {string} from Absolute path of the Markdown file containing the link.
 * @param {boolean} image
 * @returns {string}
 */
export function rewriteUrl(url, from, image = false) {
  if (!url || url.startsWith('#') || external.test(url)) return url;

  const [target, hash] = splitHash(url);
  const abs = path.resolve(path.dirname(from), decodeURI(target));
  const rel = toPosix(path.relative(docsRoot, abs));

  if (rel.endsWith('.md') && routes.has(rel)) {
    return `${site.base}/${routes.get(rel)}/${hash}`;
  }

  if (!existsSync(abs)) {
    throw new Error(`broken link "${url}" in ${toPosix(path.relative(docsRoot, from))}: nothing at ${toPosix(path.relative(repoRoot, abs))}`);
  }

  const repoRel = toPosix(path.relative(repoRoot, abs));
  if (repoRel.startsWith('..')) {
    throw new Error(`link "${url}" in ${toPosix(path.relative(docsRoot, from))} points outside the repository`);
  }

  // Pictures of the docs are copied next to the site, see scripts/prepare.mjs.
  if (image && rel.startsWith('assets/')) return `${site.base}/_docs/${rel}`;
  if (image) throw new Error(`image "${url}" in ${toPosix(path.relative(docsRoot, from))} is not in docs/assets/`);

  // A Markdown file of docs/ that isn't in nav.js is a mistake, one outside of it (openspec, server/docs) is fine.
  if (rel.endsWith('.md') && !rel.startsWith('..') && !rel.startsWith('openspec/') && !rel.startsWith('site/')) {
    throw new Error(`"${url}" in ${toPosix(path.relative(docsRoot, from))} is a page of docs/ that is missing from src/lib/nav.js`);
  }

  const kind = statSync(abs).isDirectory() ? 'tree' : 'blob';

  return `${site.repo}/${kind}/${site.branch}/${repoRel}${hash}`;
}

/** @returns {(tree: import('mdast').Root, file: import('vfile').VFile) => void} */
export function remarkDocs() {
  return (tree, file) => {
    const from = file.path;
    if (!from) return;

    visit(tree, ['link', 'image', 'definition'], (node) => {
      const n = /** @type {{ type: string; url: string }} */ (node);
      n.url = rewriteUrl(n.url, path.resolve(from), n.type === 'image');
    });
  };
}

/** @param {string} url @returns {[string, string]} */
function splitHash(url) {
  const i = url.indexOf('#');

  return i < 0 ? [url, ''] : [url.slice(0, i), url.slice(i)];
}

/** @param {string} p */
const toPosix = (p) => p.split(path.sep).join('/');
