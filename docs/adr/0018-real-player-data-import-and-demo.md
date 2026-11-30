# ADR-0018: Real player data in staging and production

- **Status:** Accepted
- **Date:** 2026-12-01
- **Supersedes:** none
- **Extends:** [0005](0005-permission-matrix.md), [0011](0011-player-match-domain-values.md),
  [0013](0013-profile-photo-storage.md), [0016](0016-m5-production-isolation.md)
- **Amends:** `CONSTRAINTS.md` floor rule on real data

## Context

The product owner approved storing real professional player profiles in
staging and production. Until now three documents banned this outright:

- `CONSTRAINTS.md`: no real club, medical, or contract data in source, fixtures,
  tests, logs, screenshots, or commits.
- `AGENTS.md` §8: use synthetic data in development, testing, and demos.
- `README.md`: do not put real personal data in the local stack.

Those rules conflated two different risks:

1. **Real personal data inside artifacts** — committed files, CI output, test
   fixtures, log lines, screenshots. It leaks silently, spreads widely, and
   cannot be recalled.
2. **Real personal data in a running, access-controlled database** that is never
   exported into the repository.

This ADR permits risk 2 in staging and production only. Risk 1 stays banned
everywhere, including in this repository, and the local `fcos` development stack
stays synthetic.

Nothing in the PRD requires a global pool of external players. The PRD scopes
Player Management to players who belong to the club. Importing a worldwide
scouting database remains a new product capability needing a PRD amendment and
an ADR-0005 permission; it is out of scope.

## Decision

### 1. The data set

A single, reviewed squad snapshot for one club, held outside the repository:

- **Squad membership, jersey numbers, and positions**: the current
  first-team-plus-loans squad from the club's Wikipedia article, whose
  `{{fs player}}` list is dated and citations to the club site.
- **Dates of birth, heights, and citizenship**: Wikidata (P569, P2048, P27),
  linked through each player's Wikipedia article to a verified QID.
- **Dominant foot and weight**: the EA SPORTS FC 25 dataset, which is the only
  free source that publishes preferred foot.

Each stored row keeps `source_wikipedia` and `source_wikidata` so provenance is
auditable. Every row is checked against ADR-0011 bounds before it is written.

### 2. What is real and what is not

| Field | Source | Status |
| --- | --- | --- |
| Full name, date of birth | Wikidata / Wikipedia | Verified |
| Nationality, position | Wikipedia squad list | Verified |
| Height | Wikidata primary, FC 25 fallback | Verified |
| Dominant foot | FC 25 only | Best available, not authoritative |
| Weight | FC 25 only | Best available, not authoritative |
| Jersey number | Wikipedia squad list | Verified for the snapshot date |

`dominant_foot` is required by ADR-0011 and is the weakest field. A player with
no value is **rejected by the importer**, not defaulted.

### 3. What remains synthetic

Tests, test fixtures, seed jobs, CI, and the local `fcos` development stack stay
synthetic. The import tool is never called from CI or from a seed job.

### 4. Import path

`tools/import/players/` writes through `POST /api/v1/players` with an Admin
bearer token. No direct SQL, no new service, no cross-service shortcut. ADR-0011
validation in `services/player` stays authoritative, and every created player
produces the audit event required by `AGENTS.md` §6.1.

The tool is idempotent on full name plus date of birth, so a re-run does not
duplicate the squad.

### 5. Medical and contract data

**Imported players are never linked to synthetic medical, contract, or
performance records.** Attaching a fabricated injury, diagnosis, salary, or
renewal to a real named person would assert false facts about them. Those tables
stay empty for import-sourced players until the club enters authentic data
through the authorized, audited paths.

### 6. Logging

Logs carry counts, ids, and skip reasons — never names, dates of birth, or
nationalities. This keeps personal data out of the New Relic pipeline, per
`AGENTS.md` §12.

The importer's preview output is gitignored. Squad and date-of-birth files are
gitignored.

## Pre-conditions before production holds this data

These are not satisfied by this ADR and must be closed before the data reaches
production. They are tracked here so the gap is explicit rather than implied:

1. **A production Clerk instance.** [ADR-0016](0016-m5-production-isolation.md)
   records that staging and production currently share one Clerk development
   instance, so a role granted for staging is also valid in production. Real
   personal data in production requires separate identity.
2. **Least-privilege data access.** Only roles permitted by
   [ADR-0005](0005-permission-matrix.md) may read player records. Import does
   not change that matrix.
3. **Backups.** Real player data enters the encrypted backup scope described in
   [backup-restore.md](../operations/backup-restore.md). It is personal data, so
   the retention and deletion path in
   [ADR-0006](0006-data-retention.md) applies to it.
4. **A deletion path.** Removing a player from production is an archive action
   per ADR-0011, and erasure requests need a documented answer. That remains
   `[VERIFY]` under the privacy review ADR-0006 already defers to.

## Consequences

- Staging and production will contain real people's names and dates of birth.
  They are identifiable individuals, not placeholders.
- The squad snapshot is dated. Transfers after the snapshot date are not
  reflected, and the club is responsible for correcting the roster.
- `dominant_foot` and `weight` come from a video game, not a club register. They
  are the best free values available and are labelled as such.
- Re-running the import is safe but does not remove players who have left. Their
  status must be changed to `released` or archived manually.
- Wikipedia and Wikidata are community-edited. A vandalized edit could reach a
  stored record, so the reviewed snapshot, not a live query, is the source of
  truth for any given import.
- The real environment now has a privacy obligation it did not have with
  synthetic data, including erasure and retention handling.

## Alternatives considered

- **Keep everything synthetic.** No privacy obligation, but does not meet the
  product requirement.
- **Sportmonks or football-data.org.** Licensed and maintained, but recurring
  cost, and the free tiers either lack player data (football-data.org) or cover
  five leagues only (Sportmonks).
- **Derive date of birth from age.** Sources publish age more often than date of
  birth. Deriving one would store a false date for a real person. Rejected on
  data-integrity grounds.
- **A live Wikidata query at request time.** Introduces an external dependency
  in the request path and accepts unreviewed edits. Rejected in favour of a
  reviewed snapshot.
- **A global scouting pool.** Changes product scope; needs a PRD amendment.
  Deferred.

## References

- [ADR-0001](0001-monorepo-layout.md), [ADR-0005](0005-permission-matrix.md),
  [ADR-0006](0006-data-retention.md), [ADR-0009](0009-error-schema.md),
  [ADR-0011](0011-player-match-domain-values.md),
  [ADR-0013](0013-profile-photo-storage.md), [ADR-0016](0016-m5-production-isolation.md)
- `AGENTS.md` §6.1, §8, §12
- [EA SPORTS FC 25 dataset](https://www.kaggle.com/datasets/nyagami/ea-sports-fc-25-database-ratings-and-stats) (Apache 2.0)
