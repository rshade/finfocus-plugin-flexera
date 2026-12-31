# Proposal

## Why

Flexera already detects cost anomalies, but `GetRecommendations` returns only
Optima recommendation rows. FinFocus core shows anomalies from
`RECOMMENDATION_CATEGORY_ANOMALY` (finfocus-spec #690 and finfocus #2379 are
closed), so this plugin can return them on the existing RPC.

## What Changes

- When anomalies are enabled, `GetRecommendations` also returns Bill Analysis
  v2 anomalies as `RECOMMENDATION_CATEGORY_ANOMALY` /
  `RECOMMENDATION_ACTION_TYPE_INVESTIGATE`.
- Anomalies stay off for a plain recommendation call. They are included when
  config `includeAnomalies` is true (`FLEXERA_INCLUDE_ANOMALIES`) or when
  `filter.category` is `RECOMMENDATION_CATEGORY_ANOMALY`.
- Detail (`expected_cost` and `observed_cost`) is fetched for the top N
  anomalies by `costImpact`. N defaults to 10 (`anomalyDetailLimit`,
  `FLEXERA_ANOMALY_DETAIL_LIMIT`).
- Dismissing a `flexera-anomaly:` id is in-process only. It does not call
  Flexera.
- Pagination stays the existing offset over the mixed visible rows.

## Capabilities

### New Capabilities

- `cost-anomalies`: how `GetRecommendations` maps Flexera Bill Analysis
  anomalies, when that query runs, how detail calls are capped, and how
  dismissal and paging treat those rows.

### Modified Capabilities

None. `plugin-launch` and `projected-cost` are unchanged.

## Impact

`internal/flexeraapi` gains index and detail calls on the shared retry helper.
`internal/server` mixes those rows into `GetRecommendations` and skips the
Flexera write on anomaly dismissal. Config, README, CLAUDE.md, the config
example, and `plugin.manifest.json` describe the option and the extra calls.
No new RPC, no live Flexera call, and no change to Optima recommendation rows
when anomalies are off.
