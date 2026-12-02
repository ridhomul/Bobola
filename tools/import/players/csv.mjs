// Minimal RFC 4180 CSV reader and a column accessor.
//
// The EA FC 25 export is quoted CSV with embedded commas and non-ASCII names.
// This avoids a dependency for a single import tool; it is not a general
// purpose parser and says so rather than pretending otherwise.

export function parseCSV(text) {
  const rows = [];
  let row = [];
  let field = "";
  let inQuotes = false;
  let index = 0;

  // Strip a UTF-8 BOM; the Kaggle export has one.
  if (text.charCodeAt(0) === 0xfeff) {
    index = 1;
  }

  for (; index < text.length; index += 1) {
    const char = text[index];

    if (inQuotes) {
      if (char === '"') {
        if (text[index + 1] === '"') {
          field += '"';
          index += 1;
        } else {
          inQuotes = false;
        }
      } else {
        field += char;
      }
      continue;
    }

    if (char === '"') {
      inQuotes = true;
    } else if (char === ",") {
      row.push(field);
      field = "";
    } else if (char === "\r") {
      // Normalized when the \n arrives.
    } else if (char === "\n") {
      row.push(field);
      rows.push(row);
      row = [];
      field = "";
    } else {
      field += char;
    }
  }

  if (field !== "" || row.length > 0) {
    row.push(field);
    rows.push(row);
  }

  return rows;
}

// Rows become objects keyed by the header. Duplicate headers (the EA FC 25
// export has an unnamed first column) are skipped rather than overwriting.
export function toRecords(text) {
  const rows = parseCSV(text);
  if (rows.length === 0) {
    return { header: [], records: [] };
  }

  const header = rows[0].map((cell) => cell.trim());
  const used = new Set();
  const keep = [];

  header.forEach((name, position) => {
    if (name === "" || used.has(name)) {
      return;
    }
    used.add(name);
    keep.push(position);
  });

  const records = [];
  for (let i = 1; i < rows.length; i += 1) {
    const cells = rows[i];
    if (cells.length === 1 && cells[0] === "") {
      continue;
    }
    const record = {};
    for (const position of keep) {
      record[header[position]] = cells[position] ?? "";
    }
    records.push(record);
  }

  return { header: header.filter((name) => name !== ""), records };
}
