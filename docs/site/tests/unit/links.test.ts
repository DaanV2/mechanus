import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { rewriteUrl } from '../../src/lib/build/remark-docs.js';
import { legacyRoute, sections, sourceRoutes } from '../../src/lib/nav.js';
import { site } from '../../src/lib/site.js';

const docs = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../..');
const from = (file: string) => path.join(docs, file);

describe('rewriteUrl', () => {
  it('leaves external links and in-page anchors alone', () => {
    expect(rewriteUrl('https://example.test/a', from('README.md'))).toBe('https://example.test/a');
    expect(rewriteUrl('#settings', from('README.md'))).toBe('#settings');
    expect(rewriteUrl('mailto:a@example.test', from('README.md'))).toBe('mailto:a@example.test');
  });

  it('turns a link to a page into its route, keeping the heading', () => {
    expect(rewriteUrl('./docker.md#update', from('getting-started/README.md'))).toBe(
      `${site.base}/get-started/docker/#update`
    );
    expect(rewriteUrl('../configuration/config-file.md', from('architecture/server.md'))).toBe(
      `${site.base}/reference/config-file/`
    );
  });

  it('turns a link to a folder or file outside the site into a GitHub link', () => {
    expect(rewriteUrl('../examples/battlemap', from('configuration/battle-maps.md'))).toBe(
      `${site.repo}/tree/${site.branch}/docs/examples/battlemap`
    );
    expect(rewriteUrl('../openspec/README.md', from('architecture/client.md'))).toBe(
      `${site.repo}/blob/${site.branch}/docs/openspec/README.md`
    );
  });

  it('fails on a link to nothing', () => {
    expect(() => rewriteUrl('./nope.md', from('architecture/server.md'))).toThrow(/broken link/);
  });

  it('serves pictures from the copied assets', () => {
    expect(rewriteUrl('../assets/overview.svg', from('architecture/README.md'), true)).toBe(
      `${site.base}/_docs/assets/overview.svg`
    );
  });
});

describe('nav', () => {
  it('has a unique route per page', () => {
    const routes = sections.flatMap((s) => s.items.map((i) => `${s.slug}/${i.slug}`));
    expect(new Set(routes).size).toBe(routes.length);
  });

  it('only points at Markdown files that exist', () => {
    for (const source of sourceRoutes().keys()) {
      expect(() => rewriteUrl(`./${path.basename(source)}`, from(source))).not.toThrow();
    }
  });

  it('keeps the old path of a page as a legacy route', () => {
    expect(legacyRoute('getting-started/README.md')).toBe('getting-started');
    expect(legacyRoute('configuration/battle-maps.md')).toBe('configuration/battle-maps');
  });
});
