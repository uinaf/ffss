import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { globSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import test from "node:test";
import { changes, license, packages, pin } from "./upstream.ts";

const root = resolve(import.meta.dirname, "../..");

test("the plugin ships no symlinks", () => {
  const links = execFileSync("git", ["ls-files", "-s"], { cwd: root, encoding: "utf8" })
    .split("\n")
    .filter(line => line.startsWith("120000 "));
  assert.deepEqual(links, []);
});

test("sync accepts content updates but stops for new files, missing files and licensing changes", () => {
  const paths = [...packages.flatMap(name => globSync(`skills/${name}/**/*.*`, { cwd: root })), license, pin];
  const files = new Map(paths.map(path => [path, readFileSync(resolve(root, path), "utf8")]));
  const skill = "skills/grilling/SKILL.md";
  assert.equal(changes(files).size, 0);
  files.set(skill, "changed");
  assert.deepEqual([...changes(files).keys()], [skill]);
  files.set("skills/grilling/extra.sh", "unexpected");
  assert.throws(() => changes(files), /file list/);
  files.delete("skills/grilling/extra.sh");
  files.delete(skill);
  assert.throws(() => changes(files), /file list/);
  files.set(skill, "changed");
  files.set(license, "changed");
  assert.throws(() => changes(files), /license/);
});
