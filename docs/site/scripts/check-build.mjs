// Fails the build when something the site must always have is missing from its output.
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const build = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', 'build');
const problems = [];

const must = (file) => {
  if (!existsSync(path.join(build, file))) problems.push(`${file} is missing from the build`);
};

must('index.html');
must('guides/config-builder/index.html');
must('reference/settings/index.html');
must('404.html');
must('schema.json');
must('pagefind/pagefind.js');

if (existsSync(path.join(build, 'schema.json'))) {
  try {
    const schema = JSON.parse(readFileSync(path.join(build, 'schema.json'), 'utf8'));
    if (!schema.properties || Object.keys(schema.properties).length < 2) {
      problems.push('schema.json has no settings');
    }
  } catch (e) {
    problems.push(`schema.json is not valid JSON: ${e.message}`);
  }
}

// The generated settings page must list real settings, not be an empty shell.
const settingsPage = path.join(build, 'reference', 'settings', 'index.html');
if (existsSync(settingsPage) && !readFileSync(settingsPage, 'utf8').includes('SERVER_PORT')) {
  problems.push('the settings reference lacks server.port, was the schema empty?');
}

// Planning material must never be published.
const walk = (dir) =>
  readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? walk(path.join(dir, e.name)) : [path.join(dir, e.name)]
  );
for (const f of walk(build)) {
  if (/openspec/i.test(path.relative(build, f))) problems.push(`${f} publishes OpenSpec material`);
}

if (problems.length) {
  console.error(problems.map((p) => `- ${p}`).join('\n'));
  process.exit(1);
}
console.log('build output ok');
