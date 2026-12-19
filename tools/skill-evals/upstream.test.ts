import assert from "node:assert/strict";
import { globSync, readFileSync, realpathSync } from "node:fs";
import { resolve } from "node:path";
import test from "node:test";
import { changes } from "./upstream.ts";

const root = resolve(import.meta.dirname, "../..");

test("each skill has exactly one working category link", () => {
  const skills = globSync("skills/*/SKILL.md", { cwd: root }).sort();
  const links = globSync("categories/*/*", { cwd: root });
  assert.deepEqual(links.map(path => `skills/${path.split("/")[2]}/SKILL.md`).sort(), skills);
  for (const link of links) {
    assert.equal(realpathSync(resolve(root, link)), resolve(root, "skills", link.split("/")[2]));
  }
});

test("sync accepts content updates but stops for new files, missing files and licensing changes", () => {
  const paths = globSync("skills/{codebase-design,diagnosing-bugs,grilling,writing-for-agents}/**/*.*", { cwd: root });
  const license = "licenses/mattpocock.txt";
  paths.push(license, "tools/skill-evals/mattpocock.rev");
  const files = new Map(paths.map(path => [path, readFileSync(resolve(root, path), "utf8")]));
  assert.equal(changes(files).size, 0);
  files.set("skills/grilling/SKILL.md", "changed");
  assert.deepEqual([...changes(files).keys()], ["skills/grilling/SKILL.md"]);
  files.set("skills/grilling/extra.sh", "unexpected");
  assert.throws(() => changes(files), /file list/);
  files.delete("skills/grilling/extra.sh");
  files.set(license, "changed");
  assert.throws(() => changes(files), /license/);
  files.delete(license);
  assert.throws(() => changes(files), /file list/);
});
