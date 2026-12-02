# Player import tool

One-off import of a real club squad into the Player service, from the EA SPORTS
FC 25 dataset. See
[ADR-0018](../../../docs/adr/0018-real-player-data-import-and-demo.md) for why
this exists, what it deliberately does not do, and the guardrails around it.

**This tool handles real personal data.** It never prints names or dates of
birth, and its preview output is gitignored. Do not commit anything it produces.

## Requirements

- Node 20 or newer. No dependencies to install.
- A Player service reachable with an Admin token, when importing for real.

## Get the data

Download `all_players.csv` from the
[Kaggle dataset](https://www.kaggle.com/datasets/nyagami/ea-sports-fc-25-database-ratings-and-stats)
(Apache 2.0). Keep it outside the repository; it is 5.7 MB and contains real
people's details.

## Build the date-of-birth file

The dataset has no date of birth, only age, and ADR-0011 requires a real date.
Deriving one from age would store a false date for a real person, so the tool
refuses to do it.

Create a CSV with the players you want:

```csv
full_name,date_of_birth
Luke Shaw,1995-07-12
Kobbie Mainoo,2005-04-19
```

Names must match the dataset's `Name` column exactly, including accents. Both
`YYYY-MM-DD` and `D/M/YYYY` are accepted. Any player without a row here is
skipped and counted, never guessed.

## Dry run

```bash
node main.mjs \
  --csv /path/to/all_players.csv \
  --team "Man Utd" \
  --dob squad-dob.csv \
  --dry-run
```

Output is counts only:

```
team: Man Utd
squad rows: 32
ready: 32
skipped: 0
dry run: no API calls made
```

Add `--json preview.json` to write the mapped players for review. That file is
gitignored.

## Import

```bash
export FCOS_API_TOKEN="<admin token>"

node main.mjs \
  --csv /path/to/all_players.csv \
  --team "Man Utd" \
  --dob squad-dob.csv \
  --api http://localhost:8090
```

The token is read from `FCOS_API_TOKEN` or `--token`. It is never logged. Rows
are created through `POST /api/v1/players`, so ADR-0011 validation and audit
events apply exactly as they do for manual entry.

Re-running is safe: a player whose name and date of birth already exist is
skipped.

## Team labels

The dataset uses `Man Utd` for the men's Premier League squad and
`Manchester Utd` for the Barclays WSL side. Matching is exact, so pick
deliberately:

```bash
--team "Man Utd"
--team "Manchester Utd"
```

## Options

| Flag | Purpose |
| --- | --- |
| `--csv <path>` | Required. Dataset CSV, or a squad subset |
| `--team <name>` | Required. Exact `Team` value |
| `--dob <path>` | Required. Hand-curated dates of birth |
| `--api <url>` | Player service base URL. Omit for a dry run |
| `--token <token>` | Bearer token. Prefer `FCOS_API_TOKEN` |
| `--name-column <c>` | Name column in the dob file (default `full_name`) |
| `--dob-column <c>` | Date column in the dob file (default `date_of_birth`) |
| `--limit <n>` | Import at most n players |
| `--status <value>` | `current_club_status` (default `active`) |
| `--dry-run` | Map and report only |
| `--json <path>` | Write the mapped players to a gitignored path |
| `--selftest` | Run offline mapping checks |

## Tests

```bash
npm test          # unit tests
node main.mjs --selftest
```

## Known limits

- **No `both` dominant foot.** The FC 25 dataset is `Right`/`Left` only, so
  ADR-0011's `both` is never produced.
- **Home Nations collapse to `GB`.** England, Scotland, Wales, and Northern
  Ireland are not ISO 3166-1 states, and ADR-0011 requires an ISO alpha-2 code.
  Wikipedia's FIFA codes (`ENG`, `SCO`, `WAL`, `NIR`) all map to `GB`.
- **Heights disagree between sources.** For 8 of 27 players, Wikidata and FC 25
  differ by more than 2 cm; the largest gap is 10 cm (Patrick Dorgu, 185 vs
  175). Wikipedia corroborates Wikidata for Dorgu and FC 25 for Karl Darlow, so
  neither source is consistently right. Treat height as approximate.
- **`dominant_foot` for five squad members was researched by hand.** FC 25 has
  no record for Tom Heaton, Ayden Heaven, Shea Lacey, Jack Fletcher, or
  Tyler Fletcher. Values were taken from at least two independent sources each:
  The FA and Premier League (Heaton, right), Wikipedia and Premier League
  (Heaven, left), Wikipedia and transfermarkt (Lacey, left), sofascore and
  transfermarkt (Jack Fletcher, left), transfermarkt and ESPN (Tyler Fletcher,
  right).
- **Four weights are blank** because sources disagree: Tom Heaton, Ayden Heaven,
  Shea Lacey, and Tyler Fletcher. Weight is optional in ADR-0011, so blank is
  more honest than a guess. `Altay Bayındır` also has no jersey number.
- **Snapshot staleness.** The squad is dated. Transfers after that date are not
  reflected, and a re-run does not mark departed players as released.
- **Injury is not a club status.** A player who is injured is still `active`;
  injury and availability belong to the Medical service, per ADR-0011.
- **Photos are not imported.** ADR-0013 allows only normalized JPEGs uploaded
  through the Player API.

## Token handling

Clerk session tokens expire after **60 seconds** by default. That is shorter than
a 32-player import, so a token copied by hand is usually dead before the run
finishes. Three ways to supply one, in order of reliability:

```bash
# 1. Mint a fresh token per run (best)
node main.mjs --mapped squad.csv --api https://staging.bobola.tech \
  --token-cmd 'cat ~/.fcos/token'

# 2. Read from a file you refresh yourself
node main.mjs --mapped squad.csv --api https://staging.bobola.tech \
  --token-file ~/.fcos/token

# 3. Environment variable
FCOS_API_TOKEN="eyJ..." node main.mjs --mapped squad.csv --api https://staging.bobola.tech
```

`--token` also exists but puts the credential in your shell history and process
list, so prefer the other three.

The token must be a Clerk **session token** carrying a `role` claim of `admin`
or `coach`. `admin` has `player:create`; `director`, `scout`, and `medical` do
not, and will get a clean `403`.

If you see `cannot read existing players: ... 401`, the token expired or is not
a session token. That check runs before any write, so a bad token creates
nothing.

## Pre-mapped mode

`--mapped` accepts a squad CSV that is already in domain values, one row per
player, when the data did not come from the FC 25 export:

```csv
full_name,date_of_birth,nationality,position,dominant_foot,height_cm,weight_kg,jersey_number,current_club_status
Bruno Fernandes,1994-09-08,PT,midfielder,right,183,69.0,8,active
```

Every column is validated against ADR-0011 before anything is sent. Blank
`height_cm`, `weight_kg`, and `jersey_number` are allowed; `dominant_foot`,
`date_of_birth`, `nationality`, `position`, and `current_club_status` are not.

