# Proposal G6: Contract Currency, Salary Representation, and Renewal Shape

- **Author:** Collaborator B (`hafidz03-abd`)
- **Date:** 2026-11-10
- **Status:** Open (Pending Product Owner Decision and Owner A Review)
- **References:** [PRD §3.5](../../docs/PRD.md#35-contract-management), [ADR-0005](../../docs/adr/0005-permission-matrix.md), [ADR-0007](../../docs/adr/0007-schema-conventions.md), [docs/api-conventions.md](../../docs/api-conventions.md)

---

## 1. Context and Problem Statement

PRD §3.5 lists `Salary` and `Renewal Information` as attributes of Contract Management, but leaves their exact database and API representations open:
- ADR-0007 states: *"Money uses `numeric` with an explicit currency column. The currency is `[VERIFY]` because the PRD does not specify one."*
- `docs/api-conventions.md` states: *"Do not use JSON floating point for money. G6 defines the money representation."*
- PRD §1.5 and §3.5 explicitly scope out automated payroll processing and electronic contract signatures for the initial phase.

This document proposes the monetary and renewal schemas for the Contract Service.

---

## 2. Proposed Currency and Salary Representation

### 2.1 Currency

We propose an explicit ISO 4217 uppercase 3-letter currency code column:
- Column: `currency` (`char(3)` or `text` with `CHECK (length(currency) = 3)`).
- Examples: `EUR`, `GBP`, `USD`, `IDR`.
- Default: **[PO DECISION]** (Recommended: club default currency, e.g. `EUR` or `GBP`).
- Contract writes require an explicit valid currency.

### 2.2 Salary Amount

To prevent floating-point rounding errors and support international salary figures:
- Column: `salary_amount` `numeric(14, 2)` (supports values up to 999,999,999,999.99 with two decimal places).
- Constraint: `salary_amount >= 0`.
- In JSON APIs: Sent and returned as a JSON string (e.g. `"150000.00"`) or an integer in minor currency units (cents), to prevent IEEE 754 float precision loss across JavaScript clients.
  - *Recommendation:* Format as fixed-decimal string in JSON: `"150000.00"`.

### 2.3 Salary Period / Frequency

Football contracts commonly express compensation in different intervals (e.g., weekly wages in the UK, monthly in South America / Asia, annual base in continental Europe):
- Column: `salary_period` `text`.
- Allowed values:
  - `weekly`
  - `monthly`
  - `annual`
- Constraint: `CHECK (salary_period IN ('weekly', 'monthly', 'annual'))`.
- Status: **[PO DECISION]**.

### 2.4 Example Representation in JSON

```json
{
  "salary": {
    "amount": "120000.00",
    "currency": "EUR",
    "period": "annual"
  }
}
```

---

## 3. Proposed Renewal Information Shape

PRD §3.5 requires tracking contract duration, expiration, and renewal information. It also explicitly forbids automated payment processing or electronic signatures.

We propose a structured renewal block that captures the standard football contract extension mechanisms (such as club-option or appearance-triggered extensions) while allowing descriptive terms:

| Field | DB Column | Type | Validation / Allowed Values | Status |
|---|---|---|---|---|
| Option Type | `renewal_option_type` | `text` | `'none'`, `'club_option'`, `'player_option'`, `'mutual_option'` | **[PO DECISION]** |
| Extension Months | `renewal_extension_months` | `integer` | Nullable; if set, `> 0` and `<= 60` | **[PO DECISION]** |
| Exercise Deadline | `renewal_notification_deadline` | `date` | Nullable; `YYYY-MM-DD`; must be `< end_date` | **[PO DECISION]** |
| Renewal Terms | `renewal_terms` | `text` | Nullable; up to 1,000 characters | **[PO DECISION]** |

### Example JSON Payload:

```json
{
  "renewal": {
    "option_type": "club_option",
    "extension_months": 12,
    "notification_deadline": "2028-05-31",
    "terms": "Club holds unilateral option to extend for an additional 12 months at 10% salary increment."
  }
}
```

When no option exists:
```json
{
  "renewal": {
    "option_type": "none"
  }
}
```

---

## 4. Privacy, Authorization, and Audit Boundaries

- **Database Isolation:** Salary and renewal columns belong exclusively to `fcos_contract` (`fcos_contract.contracts`).
- **Endpoint Isolation:** Salary and renewal details are returned **only** by `GET /api/v1/contracts/{id}` and `GET /api/v1/contracts`. General player endpoints (`/api/v1/players/...` or `/internal/v1/players/...`) must **never** receive or return these fields.
- **Log Sanitation:** Per AGENTS.md §8 and ADR-0012, contract salary, monetary figures, and renewal notes must **never** be logged in application logs or access traces.
- **Milestone 2 Seam:** In Milestone 2, only synthetic contract data is permitted. Authorization checks and audit events attach in Milestone 3 as documented in ADR-0012.

---

## 5. Decisions Required from Product Owner and Owner A

1. **[Product Owner]** Confirm the default club currency and whether multi-currency contracts are allowed.
2. **[Product Owner]** Confirm salary frequency representation: explicit period (`weekly`, `monthly`, `annual`) vs standardized annual figure.
3. **[Product Owner]** Confirm whether renewal information should be structured (`option_type`, `extension_months`, `notification_deadline`, `terms`) or an unconstrained text block.
4. **[Owner A]** Confirm JSON string representation for `numeric(14,2)` in API contracts.
