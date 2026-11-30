# ADR-0020: Provider-sourced medical records

- **Status:** Accepted
- **Date:** 2026-12-01
- **Supersedes:** none
- **Extends:** [0006](0006-data-retention.md), [0009](0009-error-schema.md),
  [0018](0018-real-player-data-import-and-demo.md)
- **Relates to:** `AGENTS.md` §6.4, §8

## Context

The Medical page needs data. A licensed injuries feed (Sportmonks) publishes, per
fixture, which players were unavailable and what type of absence it was — 562
typed codes such as `Hamstring Injury`, `Cruciate Ligament Tear`, and `Indirect
Card Suspension`.

The `medical_records` table could not store it. Seven columns are `NOT NULL`:
`injury_date`, `diagnosis`, `rehabilitation_status`, `recovery_status`,
`availability_status`, plus `injury_type` and `player_id`.

The feed supplies only three of those. It has **no injury dates** — a sidelined
record carries a `fixture_id` and nothing else, no `start_date` or `end_date`. It
has **no diagnosis**, no rehabilitation stage, and no recovery status; those are
clinical judgements made by club medical staff and are not published anywhere.

So the only way to populate the page with the existing schema was to invent an
injury date, a diagnosis, a rehabilitation stage, and a recovery status for real
named people. That is the same failure the player-import work rejected when it
refused to derive dates of birth from ages, and it is worse here because health
data is special-category data under GDPR Article 9.

Two earlier proposals were rejected for this reason:

- Writing `recovery_status: "diagnosed"` would assert that a clinician had
  examined the player. No clinician did.
- Deriving `injury_date` from the fixture date would assert "this player was
  injured on that date", when the feed only says he missed that fixture.

## Decision

Medical records carry a `source` discriminator, and the required-field rules
depend on it.

### Schema

Migration `0003_medical_record_source.sql`:

- Adds `source TEXT NOT NULL DEFAULT 'club'` with `CHECK (source IN ('club',
  'provider'))`.
- Drops `NOT NULL` from `injury_date`, `diagnosis`, `rehabilitation_status`,
  and `recovery_status`.
- Adds `chk_medical_club_fields`: a `club` row must still populate all four.
- Adds `chk_medical_provider_fields`: a `provider` row must leave
  `rehabilitation_status` and `recovery_status` **NULL**.

Existing rows default to `source = 'club'` and are unaffected.

The downgrade refuses to run while provider rows exist, rather than inventing
values to satisfy the restored `NOT NULL` constraints.

### Validation

`medical.Input` gains `Source` and switches the four clinical fields to
pointers. Validation is source-aware:

| Field | `club` | `provider` |
| --- | --- | --- |
| `injury_type` | required | required |
| `availability_status` | required | required |
| `injury_date` | required | must be absent |
| `diagnosis` | required | may be present (a human added it) |
| `rehabilitation_status` | required | **rejected** |
| `recovery_status` | required | **rejected** |

`rehabilitation_status` and `recovery_status` are not merely optional for
provider rows — supplying either returns `not_permitted_for_provider`. That
stops an invented value being dressed as provider data, and the database
constraint enforces the same rule behind the API.

`diagnosis` is the one clinical field a provider row may gain later, because a
club medic can legitimately annotate a known absence. It stays NULL on import.

### API

`GET /api/v1/medical` and `GET /api/v1/medical/{id}` return `source` always, and
return `injury_date`, `diagnosis`, `rehabilitation_status`, and
`recovery_status` as `null` for provider rows. The summary endpoint does the
same for `recovery_status`.

`POST` and `PUT` accept `source`; omitting it means `club`, so existing callers
are unaffected.

### Frontend

`MedicalRecord` marks the four clinical fields nullable and gains
`source?: MedicalSource`. The page renders `missingValue` rather than an empty
badge or a blank date. The create and edit forms still require every clinical
field, because they only create club records.

### Import

Provider rows are written with exactly what the feed asserts:

```
injury_type         <- Sportmonks type name
availability_status <- "unavailable"
source              <- "provider"
injury_date         <- NULL
diagnosis           <- NULL
rehabilitation_status <- NULL
recovery_status     <- NULL
```

## Consequences

- The Medical page can show real sidelined players without any fabricated
  clinical detail.
- Provider rows are visibly incomplete by design. That is the honest rendering:
  a blank rehabilitation status means "unknown", not "not started".
- Two sources of truth now exist for availability, and they can disagree if a
  club medic later enters a record for the same injury. Deduplication on
  `(player_id, injury_type)` is a future concern, not solved here.
- The feed has no dates, so provider rows cannot be sorted by injury date. They
  sort last under `-injury_date`, which is acceptable for an "unknown since when"
  record.
- This ADR does **not** resolve the lawful basis for storing real health data.
  `AGENTS.md` §6.4 still says medical data uses synthetic records, and ADR-0006
  still defers retention and erasure to a privacy review that has not happened.
  Importing provider data is a product-owner decision recorded here, not a
  compliance sign-off.
- A provider row asserts a real person's unavailability, which is itself health
  information. It is less sensitive than a diagnosis but still Article 9 data.

## Alternatives considered

- **Scrape news for injuries.** Unstructured, frequently speculative, and it
  converts a journalist's claim into a stored record. Rejected: a licensed feed
  is more accurate and carries clear provenance.
- **Invent dates and statuses to fit the old schema.** Fills the page quickly
  but writes false clinical facts about real people. Rejected.
- **Keep Medical empty.** Safe, but leaves the module unused. The product owner
  chose to populate it, so this was not taken.
- **A separate `player_availability` table** fed by the provider, leaving
  `medical_records` purely clinical. Cleaner separation, but a larger change and
  it duplicates player references across two modules. Deferred; the `source`
  discriminator achieves the same distinction with less surface area.

## References

- [ADR-0006](0006-data-retention.md), [ADR-0018](0018-real-player-data-import-and-demo.md)
- `AGENTS.md` §6.4, §8, §12
- [Sportmonks injuries and suspensions types](https://docs.sportmonks.com/v3/definitions/types/injuries-and-suspensions.md)
