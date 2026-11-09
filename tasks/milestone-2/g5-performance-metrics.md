# Proposal G5: Performance Metrics Definitions and Period Semantics

- **Author:** Collaborator B (`hafidz03-abd`)
- **Date:** 2026-11-10
- **Status:** Open (Pending Product Owner Decision and Owner A Review)
- **References:** [PRD §3.2](../../docs/PRD.md#32-player-performance), [ADR-0002](../../docs/adr/0002-database-ownership.md), [ADR-0007](../../docs/adr/0007-schema-conventions.md), [tasks/milestone-2/plan.md](plan.md)

---

## 1. Context and Problem Statement

PRD §3.2 specifies the following performance attributes:
- Player ID
- Match ID
- Minutes Played
- Goals
- Assists
- Passing Statistics
- Defensive Statistics
- Other approved performance metrics

PRD §3.2 requirements state:
- Each performance record must be associated with a player.
- Match ID can be used as a match reference.
- The system must validate player and match references.
- Performance data can be displayed by period or match.
- Features include: Create performance record, View performance history, Filter statistics by player, Filter statistics by match, Performance summary.

Decision Gate G5 (defined in `tasks/milestone-2/plan.md`) leaves the exact shapes of Passing Statistics, Defensive Statistics, Other Approved Metrics, and the definition of "period" open. ADR-0007 stipulates that core counts (`minutes_played`, `goals`, `assists`) are integer columns, while passing and defensive statistics must not be modeled in the database schema until definitions are formally approved.

This document proposes exact schemas, validation constraints, period filtering semantics, and the necessary cross-service contract adjustment for Match reference validation.

---

## 2. Proposed Metrics Definitions

### 2.1 Core Metrics (Mandated by PRD §3.2)

| Field | Type | Required | Validation / Constraint | Source |
|---|---|---|---|---|
| `minutes_played` | `integer` | Yes | `0` to `130` (accounts for extra time / stoppage) | PRD §3.2 |
| `goals` | `integer` | Yes | `>= 0` | PRD §3.2 |
| `assists` | `integer` | Yes | `>= 0` | PRD §3.2 |

### 2.2 Passing Statistics (PRD §3.2 "Passing Statistics")

The PRD names "Passing Statistics" without itemizing sub-metrics. We propose granular count columns:

| Field | Type | Required | Validation / Constraint | Status |
|---|---|---|---|---|
| `passes_completed` | `integer` | Yes | `>= 0` | **[PO DECISION]** |
| `passes_attempted` | `integer` | Yes | `>= passes_completed` | **[PO DECISION]** |
| `key_passes` | `integer` | No | `>= 0`, default `0` | **[PO DECISION]** |

*Passing Accuracy:* Shall **not** be stored as a floating-point column; it is a derived value calculated as `(passes_completed::float / passes_attempted) * 100` when `passes_attempted > 0`.

### 2.3 Defensive Statistics (PRD §3.2 "Defensive Statistics")

The PRD names "Defensive Statistics" without itemizing sub-metrics. We propose the standard football defensive events:

| Field | Type | Required | Validation / Constraint | Status |
|---|---|---|---|---|
| `tackles` | `integer` | Yes | `>= 0` | **[PO DECISION]** |
| `interceptions` | `integer` | Yes | `>= 0` | **[PO DECISION]** |
| `clearances` | `integer` | Yes | `>= 0` | **[PO DECISION]** |

### 2.4 Other Approved Performance Metrics (PRD §3.2)

To capture disciplinary and attacking actions relevant to performance summaries without exceeding M2 scope:

| Field | Type | Required | Validation / Constraint | Status |
|---|---|---|---|---|
| `shots` | `integer` | No | `>= 0`, default `0` | **[PO DECISION]** |
| `shots_on_target` | `integer` | No | `>= 0` and `<= shots`, default `0` | **[PO DECISION]** |
| `yellow_cards` | `integer` | Yes | `0`, `1`, or `2`; default `0` | **[PO DECISION]** |
| `red_cards` | `integer` | Yes | `0` or `1`; default `0` (if yellow_cards == 2, red_cards must be 1) | **[PO DECISION]** |

---

## 3. Period Semantics for Filtering and Summaries

### 3.1 What "Period" Means

PRD §3.2 requires:
> "Performance data can be displayed by period or match."
> "Filter statistics by player. Filter statistics by match. Performance summary."

We propose that **"period" is defined as a calendar date range**, specified via query parameters:
- `from`: ISO 8601 calendar date (`YYYY-MM-DD`), optional.
- `to`: ISO 8601 calendar date (`YYYY-MM-DD`), optional.
- If both are supplied, `from <= to`. If omitted, the query is unbounded by date.

*Alternative considered:* Defining period as named football seasons (e.g. `2025/2026`). Rejected for Milestone 2 because the PRD does not define competition seasons, tournament stages, or a Season entity.

### 3.2 Performance Summary Semantics

The summary endpoint (`GET /api/v1/performances/summary?player_id=<UUID>&from=YYYY-MM-DD&to=YYYY-MM-DD`) aggregates records for a specified player over the requested period:
- `matches_played`: `COUNT(*)`
- `total_minutes_played`: `SUM(minutes_played)`
- `total_goals`: `SUM(goals)`
- `total_assists`: `SUM(assists)`
- `total_passes_completed`: `SUM(passes_completed)`
- `total_passes_attempted`: `SUM(passes_attempted)`
- `pass_accuracy_percentage`: derived percentage (`total_passes_completed / total_passes_attempted * 100`)
- `total_tackles`: `SUM(tackles)`
- `total_interceptions`: `SUM(interceptions)`
- `total_clearances`: `SUM(clearances)`
- `total_yellow_cards`: `SUM(yellow_cards)`
- `total_red_cards`: `SUM(red_cards)`

---

## 4. Cross-Service Contract Dependency on Match Service

### 4.1 Problem: Cross-Service Query Isolation

Per ADR-0002, Performance Service connects exclusively to `fcos_performance` and **cannot perform SQL joins** with `fcos_match`.
If performance records only store `match_id (UUID)`, then filtering or aggregating performance by date range (`from` / `to`) would require:
1. Performance Service fetching all match IDs from Match Service by date range, OR
2. Performance Service fetching the match date for each performance record via HTTP during list/summary calls.

Both alternatives create severe N+1 HTTP call bottlenecks and violate operational independence.

### 4.2 Explicit Requirement for `/internal/v1/matches/{id}/reference`

To solve this cleanly within our architecture:

1. **Owner A must update `GET /internal/v1/matches/{id}/reference`** in Match Service to return `match_date`:
   ```json
   {
     "id": "7b1f5e82-2d1c-4b6e-9f3a-1a2b3c4d5e6f",
     "match_date": "2026-11-03"
   }
   ```
2. **Performance Service will store `match_date (date)`** as an immutable column in its `performances` table at creation time, populated from the validated match reference.
3. This allows `fcos_performance` to index `(player_id, match_date)` and execute date-bounded queries and aggregations entirely within its own database:
   ```sql
   SELECT COUNT(*), SUM(goals), SUM(assists)
   FROM performances
   WHERE player_id = $1 AND match_date >= $2 AND match_date <= $3;
   ```

*Uniqueness rule:* A player can have at most one performance record per match (`UNIQUE(player_id, match_id)`).

---

## 5. Decisions Required from Product Owner and Owner A

1. **[Product Owner]** Confirm the proposed metric lists:
   - Passing: `passes_completed`, `passes_attempted`, `key_passes`.
   - Defensive: `tackles`, `interceptions`, `clearances`.
   - Other: `shots`, `shots_on_target`, `yellow_cards`, `red_cards`.
2. **[Product Owner]** Confirm that "period" means calendar date range (`from` and `to` in `YYYY-MM-DD`).
3. **[Owner A]** Approve adding `match_date` (`YYYY-MM-DD`) to `GET /internal/v1/matches/{id}/reference` response payload in Match Service.
