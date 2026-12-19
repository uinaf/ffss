import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { globSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import test from "node:test";
import { changes } from "./upstream.ts";

const root = resolve(import.meta.dirname, "../..");

test("the plugin ships no symlinks", () => {
  const links = execFileSync("git", ["ls-files", "-s"], { cwd: root, encoding: "utf8" })
    .split("\n")
    .filter(line => line.startsWith("120000 "))
    .map(line => line.split("\t")[1]);
  assert.deepEqual(links, []);
});

test("the README lists each skill once", () => {
  const readme = readFileSync(resolve(root, "README.md"), "utf8");
  for (const path of globSync("skills/*/SKILL.md", { cwd: root })) {
    const name = path.split("/")[1];
    assert.equal(readme.split(`[${name}](skills/${name}/)`).length - 1, 1, name);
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
