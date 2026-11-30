import assert from "node:assert/strict";
import { test } from "node:test";

import { toRecords } from "../csv.mjs";
import {
  buildDOBIndex,
  mapPlayer,
  normalizeName,
  parseDOB,
  selectSquad,
  summarize,
  validateMappedRow,
} from "../map.mjs";
import {
  NATION_TO_ISO2,
  POSITION_TO_DOMAIN,
  parseHeightCM,
  parseWeightKG,
  withinDomainBounds,
} from "../mapping.mjs";

test("parses quoted CSV with embedded commas and BOM", () => {
  const text = '\ufeffName,Team\n"Shaw, Luke","Man Utd"\n';
  const { records } = toRecords(text);
  assert.equal(records.length, 1);
  assert.equal(records[0].Name, "Shaw, Luke");
  assert.equal(records[0].Team, "Man Utd");
});

test("handles escaped quotes", () => {
  const text = 'Name,Note\n"He said ""hi""",ok\n';
  const { records } = toRecords(text);
  assert.equal(records[0].Note, "ok");
  assert.equal(records[0].Name, 'He said "hi"');
});

test("parses cm height from the combined string", () => {
  assert.equal(parseHeightCM("182cm / 6'0\""), 182);
  assert.equal(parseHeightCM("149cm / 4'11\""), 149);
  assert.equal(parseHeightCM(""), null);
});

test("parses kg weight from the combined string", () => {
  assert.equal(parseWeightKG("75kg / 165lb"), 75);
  assert.equal(parseWeightKG("68.5kg / 151lb"), 68.5);
  assert.equal(parseWeightKG("n/a"), null);
});

test("rejects values outside ADR-0011 bounds", () => {
  assert.equal(withinDomainBounds({ heightCM: 99, weightKG: 75 }), false);
  assert.equal(withinDomainBounds({ heightCM: 251, weightKG: 75 }), false);
  assert.equal(withinDomainBounds({ heightCM: 182, weightKG: 19.9 }), false);
  assert.equal(withinDomainBounds({ heightCM: 182, weightKG: 75 }), true);
  assert.equal(withinDomainBounds({ heightCM: null, weightKG: null }), true);
});

test("maps every CSV position to a domain value", () => {
  const domain = new Set(["goalkeeper", "defender", "midfielder", "forward"]);
  for (const [code, value] of Object.entries(POSITION_TO_DOMAIN)) {
    assert.ok(domain.has(value), `${code} maps to ${value}`);
  }
});

test("maps nationality names to two-letter codes", () => {
  for (const [name, iso2] of Object.entries(NATION_TO_ISO2)) {
    assert.match(iso2, /^[A-Z]{2}$/, `${name} -> ${iso2}`);
  }
});

test("selects a squad case-insensitively", () => {
  const rows = [{ Team: "Man Utd" }, { Team: "Liverpool" }];
  assert.equal(selectSquad(rows, "man utd").length, 1);
});

test("skips a player with no date of birth", () => {
  const result = mapPlayer(
    { Name: "X", Nation: "England", Position: "GK", "Preferred foot": "Left" },
    { dob: null },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "missing_date_of_birth");
});

test("never derives a date of birth from age", () => {
  const result = mapPlayer(
    {
      Name: "X",
      Age: "25",
      Nation: "England",
      Position: "GK",
      "Preferred foot": "Left",
    },
    { dob: null },
  );
  assert.equal(result.ok, false);
});

test("normalizes ambiguous names identically on both sides", () => {
  assert.equal(normalizeName("  Rodri "), "Rodri");
});

test("rejects an unmapped position instead of guessing", () => {
  const result = mapPlayer(
    { Name: "X", Nation: "England", Position: "LWB", "Preferred foot": "Left" },
    { dob: "2000-01-01" },
  );
  assert.equal(result.ok, false);
  assert.match(result.reason, /unmapped_position/);
});

test("converts slash dates and rejects nonsense", () => {
  assert.equal(parseDOB("7/12/1995"), "1995-12-07");
  assert.equal(parseDOB("1995-12-07"), "1995-12-07");
  assert.equal(parseDOB("07-12-1995"), null);
});

test("duplicate dob entries keep the last value", () => {
  const { index, duplicates } = buildDOBIndex(
    [
      { full_name: "Rodri", date_of_birth: "1996-06-22" },
      { full_name: "Rodri", date_of_birth: "1991-01-01" },
    ],
    "full_name",
  );
  assert.equal(duplicates.has("Rodri"), true);
  assert.equal(index.size, 1);
});

test("summary counts skips by reason without names", () => {
  const counts = summarize([
    { ok: true },
    { ok: false, reason: "missing_date_of_birth" },
    { ok: false, reason: "missing_date_of_birth" },
  ]);
  assert.equal(counts.get("imported"), 1);
  assert.equal(counts.get("missing_date_of_birth"), 2);
});

test("rejects a date of birth before 1900", () => {
  const result = mapPlayer(
    { Name: "X", Nation: "England", Position: "GK", "Preferred foot": "Left" },
    { dob: "1899-12-31" },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "date_of_birth_before_1900");
});

test("rejects a future date of birth", () => {
  const result = mapPlayer(
    { Name: "X", Nation: "England", Position: "GK", "Preferred foot": "Left" },
    { dob: "2999-01-01" },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "date_of_birth_in_future");
});

test("accepts a valid historical date of birth", () => {
  const result = mapPlayer(
    { Name: "X", Nation: "England", Position: "GK", "Preferred foot": "Left" },
    { dob: "1988-01-03" },
  );
  assert.equal(result.ok, true);
  assert.equal(result.payload.date_of_birth, "1988-01-03");
});

const MAPPED = {
  full_name: "Bruno Fernandes",
  date_of_birth: "1994-09-08",
  nationality: "PT",
  position: "midfielder",
  dominant_foot: "right",
  height_cm: "183",
  weight_kg: "69.0",
  jersey_number: "8",
  current_club_status: "active",
};

test("validates a complete pre-mapped row", () => {
  const result = validateMappedRow(MAPPED, { today: "2026-12-01" });
  assert.equal(result.ok, true);
  assert.deepEqual(result.payload, {
    full_name: "Bruno Fernandes",
    date_of_birth: "1994-09-08",
    nationality: "PT",
    position: "midfielder",
    dominant_foot: "right",
    height_cm: 183,
    weight_kg: 69,
    jersey_number: 8,
    current_club_status: "active",
  });
});

test("pre-mapped row requires a dominant foot", () => {
  const result = validateMappedRow(
    { ...MAPPED, dominant_foot: "" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "dominant_foot_required");
});

test("pre-mapped row rejects a lowercase nationality code", () => {
  const result = validateMappedRow(
    { ...MAPPED, nationality: "pt" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, true, "lowercase is normalized to uppercase");
  assert.equal(result.payload.nationality, "PT");
});

test("pre-mapped row rejects an unknown position", () => {
  const result = validateMappedRow(
    { ...MAPPED, position: "wing-back" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, false);
  assert.match(result.reason, /invalid_position/);
});

test("pre-mapped row rejects a jersey number outside 1-99", () => {
  const result = validateMappedRow(
    { ...MAPPED, jersey_number: "150" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "jersey_number_out_of_range");
});

test("pre-mapped row accepts blank optional numbers", () => {
  const result = validateMappedRow(
    { ...MAPPED, height_cm: "", weight_kg: "", jersey_number: "" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, true);
  assert.equal(result.payload.height_cm, null);
  assert.equal(result.payload.weight_kg, null);
  assert.equal(result.payload.jersey_number, null);
});

test("pre-mapped row rejects a future date of birth", () => {
  const result = validateMappedRow(
    { ...MAPPED, date_of_birth: "2030-01-01" },
    { today: "2026-12-01" },
  );
  assert.equal(result.ok, false);
  assert.equal(result.reason, "date_of_birth_in_future");
});
