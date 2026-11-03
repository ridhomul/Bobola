# Project skill pack

The 25 process skills in `.opencode/skills/` are generated from
[`addyosmani/agent-skills`](https://github.com/addyosmani/agent-skills) and
adapted to Football Club OS. They are committed so every contributor and CI
agent gets the same rules without a global install.

`design-taste-frontend` is deliberately **not** here: it is generic, lives in
`~/.config/opencode/skills/design-taste-frontend`, and is unaffected by this
pack.

## Layout

| Path | Purpose |
| --- | --- |
| `.opencode/skills/<id>/` | Generated skills. Do not edit by hand. |
| `.opencode/references/` | Shared checklists linked as `../../references/<file>`. |
| `tools/skills/patches/_header.md` | Adaptation header injected into every skill. |
| `tools/skills/patches/<id>.md` | Per-skill overlay (13 skills). |
| `tools/skills/agent-skills.lock.json` | Pinned upstream commit and installed skill IDs. |
| `tools/skills/install-agent-skills.mjs` | Rebuilds the pack from the pinned clone. |
| `tools/skills/agent-skills-LICENSE.txt` | Upstream MIT license. |

`.opencode/skills/.licenses/agent-skills-LICENSE.txt` is copied there by the
installer so the generated tree carries its own license.

## Rebuild

Prerequisites: Node.js and a pristine clone of the upstream repository.

```bash
git clone https://github.com/addyosmani/agent-skills.git \
  ~/.opencode/vendor/agent-skills

node tools/skills/install-agent-skills.mjs
```

The installer:

1. Reads the commit from `agent-skills.lock.json`.
2. Checks the vendor clone out at that commit, fetching it first if the clone
   does not have it.
3. Deletes and rebuilds each skill directory from the vendor source.
4. Injects `patches/_header.md`, then `patches/<id>.md` when present.
5. Marks the GitHub Actions / Prometheus sections that the project replaces as
   superseded.
6. Copies the shared `references/` checklists to `.opencode/references/`.
7. Prunes skills that the previous lock recorded but upstream no longer ships.
   Hand-written local skills are never touched.

Set `AGENT_SKILLS_VENDOR` to use a clone at another path.

## Change an adaptation

1. Edit `tools/skills/patches/_header.md` or `tools/skills/patches/<id>.md`.
2. Add a new overlay by creating `patches/<skill-id>.md`; the installer picks
   it up automatically.
3. Re-run `node tools/skills/install-agent-skills.mjs`.
4. Review the `.opencode/skills/` diff and commit it with the patch change.

Never edit a generated `SKILL.md` directly: the next rebuild overwrites it.

## Update upstream

```bash
git -C ~/.opencode/vendor/agent-skills fetch origin main
git -C ~/.opencode/vendor/agent-skills checkout origin/main
node tools/skills/install-agent-skills.mjs --update-lock
```

`--update-lock` rewrites `agent-skills.lock.json` from the clone's current HEAD
and the installed skill set. Treat that diff like a dependency bump: read the
upstream changes, confirm the overlays still apply, and run the checks below
before committing.

## Verify

```bash
# Exactly 25 skills, one adaptation header each, no broken local links.
node - <<'NODE'
const { readdirSync, readFileSync, existsSync } = require("node:fs");
const { join, normalize } = require("node:path");
const skip = ["http://", "https://", "#", "mailto:"];
let skills = 0;
const bad = [];
for (const id of readdirSync(".opencode/skills")) {
  const md = join(".opencode/skills", id, "SKILL.md");
  if (!existsSync(md)) continue;
  skills++;
  const text = readFileSync(md, "utf8");
  if (text.split("Project adaptation — Football Club OS").length - 1 !== 1) {
    bad.push(`${id}: header count`);
  }
  for (const [, target] of text.matchAll(/\]\(([^)]+)\)/g)) {
    if (skip.some((p) => target.startsWith(p))) continue;
    const p = normalize(join(".opencode/skills", id, target.split("#")[0]));
    if (!existsSync(p)) bad.push(`${id}: ${target}`);
  }
}
console.log({ skills, bad });
NODE

# The pack is discoverable by OpenCode.
# Open a fresh session and load a skill through the `skill` tool.
```

Open a fresh session and load one skill through the `skill` tool; if a moved
directory is not advertised yet, `touch` its `SKILL.md`.

## How this pack relates to AGENTS.md

`docs/PRD.md` and `AGENTS.md` override every skill on scope, permissions, data
handling, deployment, and numeric targets. The pack repeats the constraints
that matter most:

- `ci-cd-and-automation`: Travis CI, GHCR, Docker Compose, ZAP; no GitHub
  Actions, Vercel, or Kubernetes.
- `observability-and-instrumentation`: New Relic for metrics, dashboards, logs,
  and telemetry; no parallel Prometheus/Grafana/Loki stack.
- `constraint-driven-development`: `CONSTRAINTS.md`; unknown thresholds stay
  `[VERIFY]`.
- `browser-testing-with-devtools`: localhost or authorized staging, synthetic
  data only, no medical or contract records.
- `security-and-hardening`: deny-by-default authorization, audit access to
  medical and contract data, Gitleaks/Semgrep/Trivy/Syft/Cosign.

## Security notes

- The pack is mostly Markdown. Two skills ship small scripts referenced by
  their `SKILL.md`: `constraint-driven-development/scripts/quality-gate.mjs`
  (parses Semgrep/axe reports) and `idea-refine/scripts/idea-refine.sh`
  (creates `docs/ideas/`). Both were reviewed at the pinned commit and do not
  run on skill load. No upstream hooks, `agents/`, or `commands/` are
  installed, and the vendor clone is not committed.
- Upstream content is third-party text. The lock pins the reviewed commit; an
  upstream update is a code review, not an automatic pull.
- Overlays forbid installing tools, adding MCP servers, or creating files
  without approval.
- `browser-testing-with-devtools` can inspect any page the `chrome-devtools`
  MCP server opens. Keep it on localhost/staging with an isolated profile and
  synthetic data; never production, medical, or contract records.
- The New Relic license key is read from `NEW_RELIC_LICENSE_KEY`; it is never
  written to a skill, config file, or log.
- Do not add real club, medical, or contract data to a skill, patch, example,
  or fixture.
