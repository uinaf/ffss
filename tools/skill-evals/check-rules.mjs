import fs from "node:fs";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "../..");
const rulesDir = path.join(root, "rules");
const manifestPath = path.join(root, ".cursor-plugin/plugin.json");

const entries = fs.readdirSync(rulesDir);
const mdNames = entries.filter((f) => f.endsWith(".md")).map((f) => f.slice(0, -3)).sort();
const mdcNames = entries.filter((f) => f.endsWith(".mdc")).map((f) => f.slice(0, -4)).sort();

const errors = [];

for (const name of mdNames) {
  if (!mdcNames.includes(name)) {
    errors.push(`rules/${name}.md is missing rules/${name}.mdc`);
  }
}

for (const name of mdcNames) {
  if (!mdNames.includes(name)) {
    errors.push(`rules/${name}.mdc has no matching rules/${name}.md`);
    continue;
  }

  const frontmatter = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/;
  const mdMatch = fs.readFileSync(path.join(rulesDir, `${name}.md`), "utf8").match(frontmatter);
  const match = fs.readFileSync(path.join(rulesDir, `${name}.mdc`), "utf8").match(frontmatter);

  if (!mdMatch) {
    errors.push(`rules/${name}.md is missing YAML frontmatter`);
    continue;
  }

  if (!match) {
    errors.push(`rules/${name}.mdc is missing YAML frontmatter`);
    continue;
  }

  if (!/^trigger:\s*always_on$/m.test(mdMatch[1])) {
    errors.push(`rules/${name}.md must set trigger: always_on`);
  }

  const description = (fields) => fields.match(/^description:\s*(.*)$/m)?.[1].trim();

  if (description(mdMatch[1]) !== description(match[1])) {
    errors.push(`rules/${name}.md description differs from rules/${name}.mdc`);
  }

  const md = mdMatch[2].trim();

  if (!/^alwaysApply:\s*true$/m.test(match[1])) {
    errors.push(`rules/${name}.mdc must set alwaysApply: true`);
  }

  if (!/^description:\s*\S+/m.test(match[1])) {
    errors.push(`rules/${name}.mdc must set description`);
  }

  if (match[2].trim() !== md) {
    errors.push(`rules/${name}.mdc body differs from rules/${name}.md`);
  }
}

const manifest = JSON.parse(fs.readFileSync(manifestPath, "utf8"));
const declared = Array.isArray(manifest.rules) ? manifest.rules : [];
const expected = mdcNames.map((name) => `rules/${name}.mdc`);

for (const rel of expected) {
  if (!declared.includes(rel)) {
    errors.push(`.cursor-plugin/plugin.json is missing ${rel} in rules`);
  }
}

for (const rel of declared) {
  if (!expected.includes(rel)) {
    errors.push(`.cursor-plugin/plugin.json lists unexpected rule ${rel}`);
  }
}

if (errors.length > 0) {
  for (const error of errors) {
    console.error(error);
  }
  process.exit(1);
}
