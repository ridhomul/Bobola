#!/usr/bin/env node
// Build the project-local OpenCode skill pack from a pristine upstream clone.
//
// Source:  ~/.opencode/vendor/agent-skills (override with AGENT_SKILLS_VENDOR)
// Patches: tools/skills/patches/
// Target:  .opencode/skills/ and .opencode/references/
// Lock:    tools/skills/agent-skills.lock.json
//
// The lock file pins the upstream commit. The installer checks the vendor clone
// out at that commit (fetching it if necessary), rebuilds every skill from
// scratch, and injects the Football Club OS header plus per-skill overlays.
// Re-running is idempotent, and `git pull` in the vendor clone never conflicts
// with local adaptations.
//
// Usage:
//   node tools/skills/install-agent-skills.mjs
//   node tools/skills/install-agent-skills.mjs --update-lock
//
// --update-lock rewrites the lock file from the vendor clone's current HEAD and
// the installed skill set. Review that diff like any other dependency bump.

import { execFileSync } from "node:child_process";
import {
  cpSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const scriptDir = dirname(fileURLToPath(import.meta.url));
const repoRoot = resolve(scriptDir, "../..");
const vendor =
  process.env.AGENT_SKILLS_VENDOR ??
  join(homedir(), ".opencode/vendor/agent-skills");
const skillsSrc = join(vendor, "skills");
const patches = join(scriptDir, "patches");
const dest = join(repoRoot, ".opencode/skills");
const sharedRefsDest = join(repoRoot, ".opencode/references");
const lockPath = join(scriptDir, "agent-skills.lock.json");
const licensePath = join(scriptDir, "agent-skills-LICENSE.txt");
const updateLock = process.argv.includes("--update-lock");

function fail(message) {
  console.error(`install-agent-skills: ${message}`);
  process.exit(1);
}

function git(args) {
  return execFileSync("git", args, {
    cwd: vendor,
    encoding: "utf8",
    stdio: ["ignore", "pipe", "pipe"],
  }).trim();
}

if (!existsSync(join(skillsSrc, "spec-driven-development", "SKILL.md"))) {
  fail(
    `missing vendor clone at ${vendor}\n` +
      `  git clone https://github.com/addyosmani/agent-skills.git ${vendor}\n` +
      `then re-run this installer (it checks out the commit in the lock file).`,
  );
}
if (!existsSync(join(patches, "_header.md"))) {
  fail(`missing adaptation header: ${join(patches, "_header.md")}`);
}

const lock = existsSync(lockPath)
  ? JSON.parse(readFileSync(lockPath, "utf8"))
  : null;
const pinnedCommit = lock?.commit;

if (pinnedCommit && !updateLock) {
  try {
    git(["cat-file", "-e", `${pinnedCommit}^{commit}`]);
  } catch {
    console.log(`Fetching pinned commit ${pinnedCommit} from origin...`);
    git(["fetch", "--depth", "1", "origin", pinnedCommit]);
  }
  git(["checkout", "--detach", pinnedCommit]);
  const head = git(["rev-parse", "HEAD"]);
  if (head !== pinnedCommit) {
    fail(`vendor HEAD ${head} does not match lock commit ${pinnedCommit}`);
  }
} else if (!pinnedCommit && !updateLock) {
  fail(`missing ${lockPath}; run with --update-lock to create it`);
}

const vendorCommit = git(["rev-parse", "HEAD"]);

const header = readFileSync(join(patches, "_header.md"), "utf8").trimEnd();

// Headings that would otherwise send the model down the wrong stack.
const superseded = {
  "ci-cd-and-automation": [
    [
      "## GitHub Actions Configuration",
      "## GitHub Actions Configuration (SUPERSEDED — use the Travis CI pipeline in the project adaptation above)",
    ],
    [
      "### Preview Deployments",
      "### Preview Deployments (SUPERSEDED — PRs do not deploy in this project)",
    ],
  ],
  "observability-and-instrumentation": [
    ["### 4. Metrics", "### 4. Metrics (project backend: New Relic — see adaptation above)"],
    [
      "### 5. Distributed tracing",
      "### 5. Distributed tracing (project backend: New Relic — see adaptation above)",
    ],
    ["### 6. Alerting", "### 6. Alerting (use New Relic NRQL — see adaptation above)"],
  ],
  "constraint-driven-development": [
    [
      "## Sane Defaults",
      "## Sane Defaults (do not apply in this project — numeric targets stay [VERIFY] until measured)",
    ],
  ],
};

// The shared header must appear exactly once. Upstream bodies may be reflowed,
// so guard against a stale copy being left in place as well.
const headerMarker = "Project adaptation — Football Club OS";

function inject(skillId, text) {
  const lines = text.split("\n");
  if (lines[0] !== "---") {
    throw new Error(`${skillId}: SKILL.md does not start with frontmatter`);
  }
  let close = -1;
  for (let i = 1; i < lines.length; i++) {
    if (lines[i] === "---") {
      close = i;
      break;
    }
  }
  if (close === -1) throw new Error(`${skillId}: unterminated frontmatter`);

  const overlayPath = join(patches, `${skillId}.md`);
  const overlay = existsSync(overlayPath)
    ? readFileSync(overlayPath, "utf8").trimEnd()
    : null;

  const frontmatter = lines.slice(0, close + 1).join("\n");
  const body = lines
    .slice(close + 1)
    .join("\n")
    .replace(/^\n+/, "");
  const parts = [frontmatter, "", header];
  if (overlay) parts.push("", overlay);
  parts.push("", body);
  return parts.join("\n");
}

const sourceIds = readdirSync(skillsSrc, { withFileTypes: true })
  .filter((entry) => entry.isDirectory())
  .map((entry) => entry.name)
  .filter((id) => existsSync(join(skillsSrc, id, "SKILL.md")))
  .sort();

if (sourceIds.length === 0) fail(`no skills found in ${skillsSrc}`);
mkdirSync(dest, { recursive: true });

// Prune only skills recorded in the previous lock. Hand-written local skills
// that were never part of the upstream pack are left alone.
const previous = new Set(lock?.skills ?? []);
const removed = [];
for (const entry of readdirSync(dest, { withFileTypes: true })) {
  if (!entry.isDirectory() || entry.name.startsWith(".")) continue;
  if (sourceIds.includes(entry.name)) continue;
  if (!previous.has(entry.name)) continue;
  if (!existsSync(join(dest, entry.name, "SKILL.md"))) continue;
  rmSync(join(dest, entry.name), { recursive: true, force: true });
  removed.push(entry.name);
}

const installed = [];
const overlays = [];
for (const id of sourceIds) {
  const src = join(skillsSrc, id);
  const target = join(dest, id);

  rmSync(target, { recursive: true, force: true });
  cpSync(src, target, { recursive: true });

  const skillMd = join(target, "SKILL.md");
  let text = inject(id, readFileSync(skillMd, "utf8"));
  for (const [from, to] of superseded[id] ?? []) {
    if (!text.includes(from)) {
      throw new Error(`${id}: expected heading not found: ${from}`);
    }
    text = text.replace(from, to);
  }

  const headerCount = text.split(headerMarker).length - 1;
  if (headerCount !== 1) {
    throw new Error(`${id}: expected one adaptation header, found ${headerCount}`);
  }

  writeFileSync(skillMd, text);
  installed.push(id);

  if (existsSync(join(patches, `${id}.md`))) overlays.push(id);
}

// Skills link shared checklists as ../../references/<file>. From
// .opencode/skills/<skill>/SKILL.md that resolves to .opencode/references/.
const sharedRefs = join(vendor, "references");
if (existsSync(sharedRefs)) {
  mkdirSync(sharedRefsDest, { recursive: true });
  cpSync(sharedRefs, sharedRefsDest, { recursive: true, force: true });
}

const licenseDir = join(dest, ".licenses");
mkdirSync(licenseDir, { recursive: true });
const licenseSource = existsSync(licensePath)
  ? licensePath
  : join(vendor, "LICENSE");
cpSync(licenseSource, join(licenseDir, "agent-skills-LICENSE.txt"));

if (updateLock || !lock) {
  const nextLock = {
    source: "https://github.com/addyosmani/agent-skills",
    commit: vendorCommit,
    license: "MIT",
    skills: installed,
  };
  writeFileSync(lockPath, `${JSON.stringify(nextLock, null, 2)}\n`);
  console.log(`Wrote ${lockPath} at ${vendorCommit}`);
}

console.log(`Installed ${installed.length} skills into ${dest}`);
console.log(`Overlays applied: ${overlays.length} (${overlays.join(", ")})`);
if (removed.length > 0) console.log(`Pruned: ${removed.join(", ")}`);
console.log(`Vendor commit: ${vendorCommit}`);
