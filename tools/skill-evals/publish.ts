import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { setTimeout } from "node:timers/promises";

const { GITHUB_SHA: base, GITHUB_RUN_ID: run, GITHUB_RUN_ATTEMPT: attempt, APP_TOKEN, DRY_RUN } = process.env;
if (!base || !run || !attempt || !APP_TOKEN || !["true", "false"].includes(DRY_RUN ?? "")) {
  throw new Error("Expected a GitHub Actions sync job");
}
const repo = "uinaf/ffss";
const branch = `sync/mattpocock-${run}-${attempt}`;
const api = `repos/${repo}/git/refs`;
const dryRun = DRY_RUN === "true";

function write(endpoint: string, body: object, method = "POST") {
  return execFileSync("gh", ["api", endpoint, "--method", method, "--input", "-"], {
    input: JSON.stringify(body),
    env: { ...process.env, GH_TOKEN: APP_TOKEN },
    encoding: "utf8",
  });
}

async function verify(sha: string) {
  for (let i = 0; i < 30; i++) {
    const id = execFileSync("gh", [
      "run", "list", "--workflow", "verify.yml", "--commit", sha, "--branch", branch,
      "--event", "push", "--json", "databaseId", "--jq", ".[0].databaseId // empty",
    ], { encoding: "utf8" }).trim();
    if (id) {
      execFileSync("gh", ["run", "watch", id, "--exit-status", "--interval", "10"], { stdio: "inherit" });
      return;
    }
    await setTimeout(4000);
  }
  throw new Error(`Verify did not start for ${sha}`);
}

const changed = execFileSync("git", ["diff", "--name-only", "-z", "HEAD"], { encoding: "utf8" })
  .split("\0").filter(Boolean);
const pin = "tools/skill-evals/mattpocock.rev";
if (changed.length === 0 && !dryRun) {
  console.log("Selected packages are current");
  process.exit(0);
}
if (changed.length === 0) changed.push(pin);
const additions = changed.map(path => {
  if (path !== pin && !/^skills\/(codebase-design|diagnosing-bugs|grilling|writing-for-agents)\//.test(path)) {
    throw new Error(`Unexpected file: ${path}`);
  }
  return { path, contents: readFileSync(path).toString("base64") };
});
const revision = readFileSync(pin, "utf8").trim();
write(api, { ref: `refs/heads/${branch}`, sha: base });
try {
  const query = `mutation($input: CreateCommitOnBranchInput!) {
    createCommitOnBranch(input: $input) { commit { oid } }
  }`;
  const input = {
    branch: { repositoryNameWithOwner: repo, branchName: branch },
    expectedHeadOid: base,
    message: { headline: `deps: sync Matt Pocock skills at ${revision.slice(0, 12)}` },
    fileChanges: { additions },
  };
  const result = JSON.parse(write("graphql", { query, variables: { input } }));
  const sha = result.data.createCommitOnBranch.commit.oid;
  if (typeof sha !== "string" || !/^[a-f0-9]{40}$/.test(sha) || sha === base) {
    throw new Error("Missing candidate commit");
  }
  console.log(`Checking ${sha}`);
  await verify(sha);
  if (!dryRun) write(`${api}/heads/main`, { sha, force: false }, "PATCH");
  console.log(dryRun ? "Dry run passed" : `Published ${sha}`);
} finally {
  write(`${api}/heads/${branch}`, {}, "DELETE");
}
