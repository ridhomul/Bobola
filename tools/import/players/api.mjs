// Writes players through the public Player API, never the database.
//
// Two reasons: ADR-0011 validation in services/player stays authoritative, and
// every imported row produces the audit event required by AGENTS.md §6.1.

export class PlayerAPI {
  constructor({ baseURL, token, fetchImpl = fetch }) {
    this.baseURL = baseURL.replace(/\/+$/, "");
    this.token = token;
    this.fetch = fetchImpl;
  }

  async create(payload) {
    const response = await this.fetch(`${this.baseURL}/api/v1/players`, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${this.token}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(payload),
    });

    const text = await response.text();
    let body = null;
    if (text !== "") {
      try {
        body = JSON.parse(text);
      } catch {
        body = null;
      }
    }

    if (!response.ok) {
      // The ADR-0009 envelope carries field-level reasons. Surface the code and
      // the field names only: the message may echo submitted values.
      const code = body?.error?.code ?? `http_${response.status}`;
      const fields = (body?.error?.details ?? [])
        .map((detail) => `${detail.field}:${detail.reason}`)
        .join(",");
      return { ok: false, code, fields, status: response.status };
    }

    return { ok: true, id: body?.id ?? null };
  }

  async listExisting() {
    // List is paginated and bounded (AGENTS.md §7). Walk it to build the
    // duplicate set so a re-run is safe.
    const seen = new Map();
    const limit = 100;
    let offset = 0;

    for (;;) {
      const response = await this.fetch(
        `${this.baseURL}/api/v1/players?limit=${limit}&offset=${offset}`,
        {
          headers: {
            Authorization: `Bearer ${this.token}`,
            Accept: "application/json",
          },
        },
      );

      if (!response.ok) {
        throw new Error(`listing players failed with HTTP ${response.status}`);
      }

      const body = await response.json();
      const items = body?.items ?? [];
      for (const item of items) {
        seen.set(`${item.full_name}\u0000${item.date_of_birth}`, item.id);
      }

      offset += items.length;
      if (items.length === 0 || offset >= (body?.total ?? 0)) {
        break;
      }
    }

    return seen;
  }
}
