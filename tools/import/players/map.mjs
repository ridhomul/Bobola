// Turn an EA FC 25 CSV row into an ADR-0011 Player create payload.
//
// The importer never invents a date of birth. ADR-0011 requires one, the CSV
// has only Age, and a derived DOB would be a false claim about a real person.
// The dob file supplies it; a player without an entry is skipped and reported.

import {
  FOOT_TO_DOMAIN,
  NATION_TO_ISO2,
  POSITION_TO_DOMAIN,
  parseHeightCM,
  parseWeightKG,
  withinDomainBounds,
} from "./mapping.mjs";

export function normalizeName(value) {
  return String(value).replace(/\s+/g, " ").trim();
}

// Date-only "today" in UTC, matching the service's dateOnly helper so the
// importer and the Player service agree on what "in the future" means.
export function todayISO(now = new Date()) {
  return now.toISOString().slice(0, 10);
}

// The CSV stores "D/M/YYYY" style dates in the dob file we accept; ISO input is
// also allowed so the file can be produced by hand or by a script.
export function parseDOB(raw) {
  const value = String(raw).trim();
  if (value === "") {
    return null;
  }
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    return value;
  }
  const match = /^(\d{1,2})\/(\d{1,2})\/(\d{4})$/.exec(value);
  if (!match) {
    return null;
  }
  const [, day, month, year] = match;
  return `${year}-${month.padStart(2, "0")}-${day.padStart(2, "0")}`;
}

// A squad file can legitimately contain names that appear twice in the FC 25
// export. Team plus position is not a reliable key, so the dob file is keyed by
// the CSV Name and an optional --name-column override handles the collision.
export function buildDOBIndex(dobRecords, nameColumn) {
  const index = new Map();
  const duplicates = new Set();

  for (const record of dobRecords) {
    const name = normalizeName(record[nameColumn] ?? "");
    if (name === "") {
      continue;
    }
    if (index.has(name)) {
      duplicates.add(name);
    }
    index.set(name, record);
  }

  return { index, duplicates };
}

export function selectSquad(records, team) {
  const wanted = team.trim().toLowerCase();
  return records.filter((record) => String(record.Team ?? "").trim().toLowerCase() === wanted);
}

export function mapPlayer(record, { dob, defaultStatus = "active" }) {
  const skip = (reason, field) => ({ ok: false, reason, field, name: record.Name });

  const fullName = normalizeName(record.Name ?? "");
  if (fullName === "") {
    return skip("missing_name", "name");
  }

  const nationRaw = String(record.Nation ?? "").trim();
  const nationality = NATION_TO_ISO2[nationRaw];
  if (!nationality) {
    return skip(`unmapped_nation:${nationRaw}`, "nationality");
  }

  const positionRaw = String(record.Position ?? "").trim();
  const position = POSITION_TO_DOMAIN[positionRaw];
  if (!position) {
    return skip(`unmapped_position:${positionRaw}`, "position");
  }

  const footRaw = String(record["Preferred foot"] ?? "").trim();
  const dominantFoot = FOOT_TO_DOMAIN[footRaw];
  if (!dominantFoot) {
    return skip(`unmapped_foot:${footRaw}`, "dominant_foot");
  }

  const heightCM = parseHeightCM(record.Height ?? "");
  const weightKG = parseWeightKG(record.Weight ?? "");

  if (!withinDomainBounds({ heightCM, weightKG })) {
    return skip("outside_domain_bounds", "height_cm/weight_kg");
  }

  if (dob === null) {
    return skip("missing_date_of_birth", "date_of_birth");
  }

  // ADR-0011: not before 1900-01-01 and not in the future. A bad hand-entered
  // date must fail here rather than reach the service as a 422.
  const birthDate = new Date(`${dob}T00:00:00Z`);
  if (Number.isNaN(birthDate.getTime())) {
    return skip("invalid_date_of_birth", "date_of_birth");
  }
  if (dob < "1900-01-01") {
    return skip("date_of_birth_before_1900", "date_of_birth");
  }
  if (dob > todayISO()) {
    return skip("date_of_birth_in_future", "date_of_birth");
  }

  return {
    ok: true,
    payload: {
      full_name: fullName,
      date_of_birth: dob,
      nationality,
      position,
      dominant_foot: dominantFoot,
      height_cm: heightCM,
      weight_kg: weightKG,
      jersey_number: null,
      current_club_status: defaultStatus,
    },
  };
}

// Validate a pre-mapped squad file: one row per player, already in domain
// values. Used when the data comes from Wikidata rather than the EA FC 25 CSV.
export function validateMappedRow(row, { today = todayISO() } = {}) {
  const name = normalizeName(row.full_name ?? "");
  if (name === "") {
    return { ok: false, reason: "missing_name" };
  }

  const dob = String(row.date_of_birth ?? "").trim();
  if (dob === "") {
    return { ok: false, reason: "missing_date_of_birth" };
  }
  if (!/^\d{4}-\d{2}-\d{2}$/.test(dob)) {
    return { ok: false, reason: "invalid_date_of_birth" };
  }
  if (dob < "1900-01-01") {
    return { ok: false, reason: "date_of_birth_before_1900" };
  }
  if (dob > today) {
    return { ok: false, reason: "date_of_birth_in_future" };
  }

  const nationality = String(row.nationality ?? "").trim().toUpperCase();
  if (!/^[A-Z]{2}$/.test(nationality)) {
    return { ok: false, reason: "invalid_nationality" };
  }

  const position = String(row.position ?? "").trim();
  if (!["goalkeeper", "defender", "midfielder", "forward"].includes(position)) {
    return { ok: false, reason: `invalid_position:${position}` };
  }

  const foot = String(row.dominant_foot ?? "").trim();
  if (foot === "") {
    return { ok: false, reason: "dominant_foot_required" };
  }
  if (!["left", "right", "both"].includes(foot)) {
    return { ok: false, reason: `invalid_dominant_foot:${foot}` };
  }

  const status = String(row.current_club_status ?? "").trim() || "active";
  if (!["active", "loaned_out", "suspended", "retired", "released"].includes(status)) {
    return { ok: false, reason: `invalid_status:${status}` };
  }

  const intOrNull = (value, min, max, label) => {
    const raw = String(value ?? "").trim();
    if (raw === "") {
      return { value: null };
    }
    const number = Number(raw);
    if (!Number.isInteger(number)) {
      return { error: `invalid_${label}` };
    }
    if (number < min || number > max) {
      return { error: `${label}_out_of_range` };
    }
    return { value: number };
  };

  const height = intOrNull(row.height_cm, 100, 250, "height_cm");
  if (height.error) {
    return { ok: false, reason: height.error };
  }
  const jersey = intOrNull(row.jersey_number, 1, 99, "jersey_number");
  if (jersey.error) {
    return { ok: false, reason: jersey.error };
  }

  let weight = null;
  const rawWeight = String(row.weight_kg ?? "").trim();
  if (rawWeight !== "") {
    const number = Number(rawWeight);
    if (!Number.isFinite(number)) {
      return { ok: false, reason: "invalid_weight_kg" };
    }
    if (number < 20 || number > 250) {
      return { ok: false, reason: "weight_kg_out_of_range" };
    }
    if (Math.abs(number * 10 - Math.round(number * 10)) > 1e-9) {
      return { ok: false, reason: "weight_kg_needs_one_decimal" };
    }
    weight = number;
  }

  return {
    ok: true,
    payload: {
      full_name: name,
      date_of_birth: dob,
      nationality,
      position,
      dominant_foot: foot,
      height_cm: height.value,
      weight_kg: weight,
      jersey_number: jersey.value,
      current_club_status: status,
    },
  };
}

export function summarize(results) {
  const counts = new Map();
  for (const result of results) {
    if (result.ok) {
      counts.set("imported", (counts.get("imported") ?? 0) + 1);
    } else {
      counts.set(result.reason, (counts.get(result.reason) ?? 0) + 1);
    }
  }
  return counts;
}
