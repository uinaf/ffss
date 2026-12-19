import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../../", import.meta.url));
const source = "https://github.com/mattpocock/skills.git";
export const pin = "tools/skill-evals/mattpocock.rev";
export const license = "licenses/mattpocock.txt";
const skills = [
  "engineering/codebase-design",
  "engineering/diagnosing-bugs",
  "productivity/grilling",
  "productivity/writing-for-agents",
];
export const packages = skills.map(skill => skill.split("/")[1]);

function snapshot(repo: string, ref: string) {
  const git = (...args: string[]) =>
    execFileSync("git", args, { cwd: repo, encoding: "utf8", maxBuffer: 512_000 });
  git("fetch", "--quiet", "--no-tags", "--depth=1", source, ref);
  const revision = git("rev-parse", "FETCH_HEAD").trim();
  const files = new Map<string, string>();
  skills.forEach((skill, i) => {
    const prefix = `skills/${skill}/`;
    const entries = git("ls-tree", "-rz", revision, "--", prefix).split("\0").filter(Boolean);
    for (const entry of entries) {
      const [meta, path, ...extra] = entry.split("\t");
      if (!meta.startsWith("100644 blob ") || extra.length) {
        throw new Error(`Unsupported upstream entry: ${entry}`);
      }
      const relative = path.slice(prefix.length);
      if (!/^(?:[\w-]+\/)*[\w-]+(?:\.[\w-]+)+$/.test(relative)) {
        throw new Error(`Unexpected skill path: ${path}`);
      }
      files.set(`skills/${packages[i]}/${relative}`, git("show", `${revision}:${path}`));
    }
    if (!files.has(`skills/${packages[i]}/SKILL.md`)) throw new Error(`Missing ${skill}`);
  });
  files.set(license, git("show", `${revision}:LICENSE`));
  files.set(pin, `${revision}\n`);
  return files;
}

export function changes(files: Map<string, string>) {
  const paths = execFileSync("git", ["ls-files", "--", ...packages.map(name => `skills/${name}`), license, pin],
    { cwd: root, encoding: "utf8" }).trim().split("\n");
  if (paths.length !== files.size || paths.some(path => !files.has(path))) {
    throw new Error("Upstream file list changed. Review the selected packages before updating.");
  }
  const changed = new Map([...files].filter(([path, text]) => readFileSync(join(root, path), "utf8") !== text));
  if (changed.has(license)) throw new Error("Upstream license changed");
  return changed;
}

if (import.meta.main) {
  const mode = process.argv[2];
  if (!["--check", "--update", "--import"].includes(mode)) throw new Error("Use --check, --update or --import");
  const repo = mkdtempSync(join(tmpdir(), "ffss-skills-"));
  try {
    execFileSync("git", ["init", "--quiet", "--bare", repo]);
    const revision = readFileSync(join(root, pin), "utf8").trim();
    if (!/^[0-9a-f]{40}$/.test(revision)) throw new Error("Invalid upstream revision");
    const files = snapshot(repo, mode === "--update" ? "refs/heads/main" : revision);
    const delta = mode === "--import" ? files : changes(files);
    if (mode === "--check" && delta.size) throw new Error(`Upstream drift: ${[...delta.keys()].join(", ")}`);
    if (mode === "--update" && delta.size === 1 && delta.has(pin)) delta.clear();
    if (mode === "--import") {
      for (const name of packages) rmSync(join(root, "skills", name), { recursive: true, force: true });
    }
    for (const [path, content] of delta) {
      const destination = join(root, path);
      mkdirSync(dirname(destination), { recursive: true });
      writeFileSync(destination, content);
    }
    console.log(`Updated ${delta.size} files`);
  } finally {
    rmSync(repo, { recursive: true, force: true });
  }
}
