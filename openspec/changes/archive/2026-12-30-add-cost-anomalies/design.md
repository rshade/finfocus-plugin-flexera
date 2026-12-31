# Design

## Context

See proposal.md for why. `GetRecommendations` already maps Optima rows,
hides `excluded_recommendation_ids` and in-process dismissals, and pages
with an integer offset (`internal/server/recommendations.go`). Cost calls
go through `internal/flexeraapi.Client` and `doWithRetry`. The pinned
unified client exposes `BillAnalysisAnomaliesIndex` (`POST
.../v2/anomalies`, body `BillAnalysisIndexRequestBody`) and
`BillAnalysisAnomaliesSummary` (`GET .../v2/anomalies/{id}`, response
`BillAnalysisAnomalyDetails`). `finfocus-spec` v0.8.10
`ValidateRecommendationAnomaly` requires `window_start`, a resource or at
least one dimension, category ANOMALY, non-negative expected and observed
costs, and a `window_end` that is after `window_start` when set. Negative
`estimated_savings` is valid only for category ANOMALY.

## Goals / Non-Goals

**Goals:**

- Return mapped anomalies from the existing RPC when config or
  `filter.category` asks for them.
- Keep a plain `GetRecommendations` call free of anomaly HTTP.
- Cap detail calls and reuse the offset page token.
- Dismiss `flexera-anomaly:` ids without a Flexera write.

**Non-Goals:**

- Querying both `BilledCost` and `EffectiveCost`.
- Calling `/anomalies/report` or the legacy anomaly package.
- Creating a Flexera anomaly status, or a second page-token format.
- A live Flexera call.

## Decisions

### EffectiveCost over a 90-day window

The index metric is `EffectiveCost`, sorted by `costImpact` descending.
`startAt` is 90 days before tomorrow UTC, and `endAt` is tomorrow UTC
(exclusive). One metric avoids a second full index. Effective cost matches
the plugin's amortized cost metric more closely than invoice `BilledCost`.

Alternative: `BilledCost`. Rejected as the default because the rest of
this plugin reports amortized cost. Alternative: caller-selected metric.
Rejected because the request has no metric field and a new config knob is
not required to meet the issue.

### Direct dates, then drop what the validator rejects

`window_start` is `startDate` at 00:00 UTC. `window_end` is `endDate` at
00:00 UTC only when that instant is strictly after `window_start`. A
same-day end leaves `window_end` unset rather than adding a day. No
`startDate`, an `endDate` before `startDate`, a non-finite `costImpact`,
an empty id, or zero surviving dimensions drops the anomaly. Detail sums
use inclusive calendar dates. A negative or non-finite sum leaves
`expected_cost` and `observed_cost` unset. `deviation_unit` stays empty
because `metrics` is `map[string]float64`. Text over 128 bytes is omitted,
not truncated. Invalid dimension entries are dropped; if more than 32
valid entries remain, the sorted keys keep the first 32.

Alternative: add one day so a same-day end satisfies the exclusive
`window_end` rule. Rejected because that timestamp is not a value Flexera
sent.

### Detail budget before paging

Visible anomalies (after skip, exclusion, and dismissal) are sorted by
`costImpact` descending, then id. The first N get detail. N is
`anomalyDetailLimit` when positive, otherwise 10. The client pages the
index at 1000 until a short page, `pagination.total`, or 20 pages. Local
offset paging then walks Optima rows first and anomalies second. A set
`filter.category` keeps only that category, so ANOMALY does not return
Optima COST rows and COST does not fetch anomalies.

### Dismissal prefix

`DismissRecommendation` records a `flexera-anomaly:` id with the existing
in-process map and returns success without
`UpdateRecommendationStatus`. Optima ids still update Flexera.

### One client interface

`AnomaliesIndex` and `AnomalyDetails` sit on `flexeraapi.Client` and use
`doWithRetry`. The server fake client implements them. No second HTTP
stack.

## Risks / Trade-offs

- [Only EffectiveCost anomalies are returned] → Document the metric. A
  later change can add BilledCost if an org needs it.
- [Index capped at 20 pages of 1000] → Stops a bad `total` from looping.
  An org with more than 20,000 anomalies in 90 days would be truncated.
- [Same-day anomalies have no `window_end`] → They still have a required
  `window_start` and can carry detail sums for that day.
- [N+1 detail calls] → Capped at N and documented. The rest of the list
  has no expected or observed cost.
- [Category filter now drops non-matching rows] → Previously
  `filter.category` was ignored. COST still matches every Optima row,
  because those rows are category COST. Other categories return no Optima
  rows.

## Migration Plan

Config defaults leave anomalies off, so existing callers see the same
Optima list. Rollback is reverting the commit. No data migration.

## Open Questions

None that change the spec. Whether an org wants `BilledCost` as well can
wait.
