#!/usr/bin/env node
// Import a real squad into the Player service from the EA FC 25 Kaggle export.
//
//   node main.mjs --csv all_players.csv --team "Man Utd" \
//     --dob squad-dob.csv --dry-run
//
//   node main.mjs --csv all_players.csv --team "Man Utd" \
//     --dob squad-dob.csv --api http://localhost:8090 --token "$TOKEN"
//
// The date of birth is never derived from Age. ADR-0011 requires a real date and
// the CSV has none, so players without a dob entry are reported and skipped.
//
// The API token comes from --token or FCOS_API_TOKEN and is never logged.
//
// See docs/adr/0018-real-player-data-import-and-demo.md for the guardrails this
// tool is built to satisfy.

import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

import { PlayerAPI } from "./api.mjs";
import { toRecords } from "./csv.mjs";
import {
  buildDOBIndex,
  mapPlayer,
  normalizeName,
  parseDOB,
  selectSquad,
  summarize,
  validateMappedRow,
} from "./map.mjs";

const USAGE = `Usage: node main.mjs --csv <file> --team <name> --dob <file> [options]

Required:
  --csv <path>        EA FC 25 all_players.csv (or a squad subset)
  --team <name>       Exact Team value, e.g. "Man Utd"
  --dob <path>        CSV of full_name,date_of_birth

Options:
  --mapped <path>     Pre-mapped squad CSV; implies no --csv/--team/--dob
  --api <url>         Player service base URL; omit for --dry-run
  --token <token>     Bearer token; defaults to FCOS_API_TOKEN
  --token-file <p>    Read the bearer token from a file (safer than --token)
  --token-cmd <cmd>   Run a command to mint a fresh token (Clerk tokens live
                      60s by default, so this is the reliable option)
  --name-column <c>   Column in the dob file holding the player name
                      (default: full_name)
  --dob-column <c>    Column in the dob file holding the date of birth
                      (default: date_of_birth)
  --limit <n>         Import at most n players
  --status <value>    current_club_status (default: active)
  --dry-run           Map and report only; never calls the API
  --json <path>       Write the dry-run preview here (gitignored)
  --selftest          Run offline mapping checks and exit
  --help              Show this message
`;

function parseArgs(argv) {
  const args = {};
  for (let i = 0; i < argv.length; i += 1) {
    const token = argv[i];
    if (!token.startsWith("--")) {
      throw new Error(`unexpected argument: ${token}`);
    }
    const key = token.slice(2);
    if (key === "dry-run" || key === "selftest" || key === "help") {
      args[key] = true;
      continue;
    }
    const value = argv[i + 1];
    if (value === undefined || value.startsWith("--")) {
      throw new Error(`missing value for --${key}`);
    }
    args[key] = value;
    i += 1;
  }
  return args;
}

function readCSV(path) {
  const { records } = toRecords(readFileSync(resolve(path), "utf8"));
  return records;
}

function selftest() {
  const failures = [];
  const check = (label, actual, expected) => {
    const a = JSON.stringify(actual);
    const e = JSON.stringify(expected);
    if (a !== e) {
      failures.push(`${label}: expected ${e}, got ${a}`);
    }
  };

  check(
    "map full row",
    mapPlayer(
      {
        Name: "Kylian Mbappé",
        Nation: "France",
        Position: "ST",
        "Preferred foot": "Right",
        Height: "182cm / 6'0\"",
        Weight: "75kg / 165lb",
      },
      { dob: "1998-12-20" },
    ),
    {
      ok: true,
      payload: {
        full_name: "Kylian Mbappé",
        date_of_birth: "1998-12-20",
        nationality: "FR",
        position: "forward",
        dominant_foot: "right",
        height_cm: 182,
        weight_kg: 75,
        jersey_number: null,
        current_club_status: "active",
      },
    },
  );

  check(
    "missing dob is skipped",
    mapPlayer(
      {
        Name: "Test Player",
        Nation: "England",
        Position: "GK",
        "Preferred foot": "Left",
        Height: "190cm",
        Weight: "80kg",
      },
      { dob: null },
    ).reason,
    "missing_date_of_birth",
  );

  check("english nationality collapses to GB", mapPlayer(
    { Name: "A", Nation: "England", Position: "GK", "Preferred foot": "Right" },
    { dob: "2000-01-01" },
  ).payload.nationality, "GB");

  check("holland maps to NL", mapPlayer(
    { Name: "A", Nation: "Holland", Position: "CB", "Preferred foot": "Right" },
    { dob: "2000-01-01" },
  ).payload.nationality, "NL");

  check("unmapped nation skipped", mapPlayer(
    { Name: "A", Nation: "Atlantis", Position: "CB", "Preferred foot": "Right" },
    { dob: "2000-01-01" },
  ).reason, "unmapped_nation:Atlantis");

  check("dmy dob normalized", parseDOB("20/12/1998"), "1998-12-20");
  check("iso dob preserved", parseDOB("1998-12-20"), "1998-12-20");
  check("bad dob rejected", parseDOB("not-a-date"), null);

  check("name whitespace collapsed", normalizeName("  Luke   Shaw "), "Luke Shaw");

  const { index } = buildDOBIndex(
    [
      { full_name: "Luke Shaw", date_of_birth: "1995-07-12" },
      { full_name: "  ", date_of_birth: "1995-07-12" },
    ],
    "full_name",
  );
  check("dob index built", index.get("Luke Shaw").date_of_birth, "1995-07-12");
  check("blank dob rows ignored", index.size, 1);

  const summary = summarize([
    { ok: true },
    { ok: false, reason: "missing_date_of_birth" },
  ]);
  check("summary counts", [...summary], [["imported", 1], ["missing_date_of_birth", 1]]);

  if (failures.length > 0) {
    console.error(`selftest FAILED (${failures.length})`);
    for (const failure of failures) {
      console.error(`  - ${failure}`);
    }
    process.exitCode = 1;
    return;
  }

  console.log("selftest passed");
}

// Resolve a bearer token without ever echoing it. --token-cmd exists because
// Clerk session tokens live 60 seconds by default, so a token pasted or copied
// by hand is usually dead before the import finishes. A command that mints a
// fresh one keeps the run alive.
function resolveToken(args) {
  if (args.token) {
    return args.token;
  }
  if (args["token-file"]) {
    const raw = readFileSync(resolve(args["token-file"]), "utf8").trim();
    return raw === "" ? null : raw;
  }
  if (args["token-cmd"]) {
    try {
      return execFileSync("sh", ["-c", args["token-cmd"]], {
        encoding: "utf8",
        stdio: ["ignore", "pipe", "ignore"],
      }).trim();
    } catch {
      return null;
    }
  }
  return process.env.FCOS_API_TOKEN ?? null;
}

async function runMapped(args) {
  if (!args.mapped) {
    console.error("--mapped requires a path");
    process.exitCode = 2;
    return;
  }

  const records = readCSV(args.mapped);
  const results = records.map((row) => validateMappedRow(row));

  const ready = results.filter((result) => result.ok);
  const skipped = results.filter((result) => !result.ok);
  const limited = args.limit ? ready.slice(0, Number(args.limit)) : ready;

  if (args.json) {
    const preview = limited.map((result) => result.payload);
    const { writeFileSync } = await import("node:fs");
    writeFileSync(resolve(args.json), `${JSON.stringify(preview, null, 2)}\n`);
    console.log(`wrote dry-run preview to ${args.json} (keep this out of git)`);
  }

  console.log("source: pre-mapped squad file");
  console.log(`rows: ${records.length}`);
  console.log(`ready: ${limited.length}`);
  console.log(`skipped: ${skipped.length}`);
  if (skipped.length > 0) {
    for (const [reason, count] of summarize(skipped)) {
      if (reason !== "imported") {
        console.log(`  ${reason}: ${count}`);
      }
    }
    if (skipped.some((result) => result.reason === "dominant_foot_required")) {
      console.log("  -> add dominant_foot (left/right/both) for these players and re-run");
    }
  }

  const incomplete = limited.filter(
    (result) => !result.payload.dominant_foot || !result.payload.height_cm,
  ).length;
  if (incomplete > 0) {
    console.log(`  warning: ${incomplete} row(s) missing dominant_foot or height_cm`);
  }

  if (args["dry-run"] || !args.api) {
    console.log("dry run: no API calls made");
    return;
  }

  const token = resolveToken(args);
  if (!token) {
    console.error("a token is required: pass --token, --token-file, --token-cmd, or set FCOS_API_TOKEN");
    process.exitCode = 2;
    return;
  }

  const api = new PlayerAPI({ baseURL: args.api, token });

  let existing;
  try {
    existing = await api.listExisting();
  } catch (error) {
    // A 401 here almost always means an expired or wrong token. Say so plainly
    // instead of printing a stack trace from inside the loop.
    console.error(`cannot read existing players: ${error.message}`);
    if (String(error.message).includes("401")) {
      console.error("the token was rejected. Check that it:");
      console.error("  - is a Clerk session token, not an API key");
      console.error("  - has not expired (Clerk defaults to 60 seconds)");
      console.error("  - is complete; a truncated JWT fails signature verification");
      console.error("  - belongs to an admin or coach user, which are the roles holding player:create");
    } else {
      console.error("check that the token is valid and the API URL is correct");
    }
    process.exitCode = 1;
    return;
  }

  let created = 0;
  for (const result of limited) {
    const key = `${result.payload.full_name}\u0000${result.payload.date_of_birth}`;
    if (existing.has(key)) {
      console.log("skip: already present");
      continue;
    }
    const outcome = await api.create(result.payload);
    if (outcome.ok) {
      created += 1;
      existing.set(key, outcome.id);
    } else {
      console.error(`import failed: ${outcome.code} ${outcome.fields}`.trim());
    }
  }

  console.log(`created: ${created}`);
}

async function main() {
  let args;
  try {
    args = parseArgs(process.argv.slice(2));
  } catch (error) {
    console.error(`${error.message}\n\n${USAGE}`);
    process.exitCode = 2;
    return;
  }

  if (args.help) {
    console.log(USAGE);
    return;
  }

  if (args.selftest) {
    selftest();
    return;
  }

  if (args.mapped) {
    await runMapped(args);
    return;
  }

  if (!args.csv || !args.team || !args.dob) {
    console.error(`--csv, --team and --dob are required\n\n${USAGE}`);
    process.exitCode = 2;
    return;
  }

  const nameColumn = args["name-column"] ?? "full_name";
  const dobColumn = args["dob-column"] ?? "date_of_birth";
  const status = args.status ?? "active";

  const squad = selectSquad(readCSV(args.csv), args.team);
  if (squad.length === 0) {
    console.error(`no players found for team "${args.team}"`);
    process.exitCode = 1;
    return;
  }

  const dobRecords = readCSV(args.dob);
  const { index } = buildDOBIndex(dobRecords, nameColumn);

  const results = [];
  for (const record of squad) {
    const name = normalizeName(record.Name ?? "");
    const entry = index.get(name);
    const dob = entry ? parseDOB(entry[dobColumn] ?? "") : null;
    results.push({ record, ...mapPlayer(record, { dob, defaultStatus: status }) });
  }

  const ready = results.filter((result) => result.ok);
  const skipped = results.filter((result) => !result.ok);
  const limited = args.limit ? ready.slice(0, Number(args.limit)) : ready;

  // Names are personal data (AGENTS.md §12). Only with --json, which writes to a
  // gitignored path, does the tool emit identifying detail.
  if (args.json) {
    const preview = limited.map((result) => ({
      full_name: result.payload.full_name,
      date_of_birth: result.payload.date_of_birth,
      nationality: result.payload.nationality,
      position: result.payload.position,
      dominant_foot: result.payload.dominant_foot,
      height_cm: result.payload.height_cm,
      weight_kg: result.payload.weight_kg,
    }));
    const { writeFileSync } = await import("node:fs");
    writeFileSync(resolve(args.json), `${JSON.stringify(preview, null, 2)}\n`);
    console.log(`wrote dry-run preview to ${args.json} (keep this out of git)`);
  }

  console.log(`team: ${args.team}`);
  console.log(`squad rows: ${squad.length}`);
  console.log(`ready: ${limited.length}`);
  console.log(`skipped: ${skipped.length}`);
  if (skipped.length > 0) {
    const counts = summarize(skipped);
    for (const [reason, count] of counts) {
      if (reason !== "imported") {
        console.log(`  ${reason}: ${count}`);
      }
    }
    if (skipped.some((result) => result.reason === "missing_date_of_birth")) {
      const missing = skipped.filter((r) => r.reason === "missing_date_of_birth").length;
      console.log(`  -> add ${missing} row(s) to ${args.dob} and re-run`);
    }
  }

  if (args["dry-run"] || !args.api) {
    console.log("dry run: no API calls made");
    if (!args["dry-run"] && !args.api) {
      console.log("pass --api <url> and a token to import");
    }
    return;
  }

  const token = resolveToken(args);
  if (!token) {
    console.error("a token is required: pass --token, --token-file, --token-cmd, or set FCOS_API_TOKEN");
    process.exitCode = 2;
    return;
  }

  const api = new PlayerAPI({ baseURL: args.api, token });
  const existing = await api.listExisting();

  let created = 0;
  for (const result of limited) {
    const key = `${result.payload.full_name}\u0000${result.payload.date_of_birth}`;
    if (existing.has(key)) {
      console.log("skip: already present");
      continue;
    }

    const outcome = await api.create(result.payload);
    if (outcome.ok) {
      created += 1;
      existing.set(key, outcome.id);
    } else {
      console.error(`import failed: ${outcome.code} ${outcome.fields}`.trim());
    }
  }

  console.log(`created: ${created}`);
}

await main();
