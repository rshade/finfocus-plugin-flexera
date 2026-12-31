# cost-anomalies Specification

## Purpose

Defines when `GetRecommendations` returns Flexera Bill Analysis cost
anomalies, how each anomaly is mapped onto an ANOMALY recommendation, and
how dismissal and paging treat those rows.

## Requirements

### Requirement: Anomalies are opt-in

`GetRecommendations` SHALL return only Optima recommendation rows unless
anomalies are requested. Anomalies SHALL be requested when config
`includeAnomalies` is true or when `filter.category` is
`RECOMMENDATION_CATEGORY_ANOMALY`. The plugin SHALL NOT add a second
recommendation RPC.

#### Scenario: Plain recommendation call

- **WHEN** `includeAnomalies` is false and `filter.category` is unset
- **THEN** the plugin does not call the Bill Analysis anomaly index and
  returns only the Optima rows it returns today

#### Scenario: Config enables anomalies

- **WHEN** `includeAnomalies` is true and `filter.category` is unset
- **THEN** the response includes mapped Flexera anomalies together with
  the visible Optima rows

#### Scenario: Category filter requests anomalies

- **WHEN** `filter.category` is `RECOMMENDATION_CATEGORY_ANOMALY`
- **THEN** the plugin queries anomalies even if `includeAnomalies` is
  false, and it omits Optima rows because their category is not ANOMALY

#### Scenario: Another category excludes anomalies

- **WHEN** `includeAnomalies` is true and `filter.category` is
  `RECOMMENDATION_CATEGORY_COST`
- **THEN** the plugin does not call the anomaly index

### Requirement: Map a Flexera anomaly onto an ANOMALY recommendation

Each returned anomaly SHALL use category ANOMALY, action INVESTIGATE, id
`flexera-anomaly:<id>`, and source `flexera`. Impact currency SHALL be
the org currency. Estimated savings SHALL be rounded `costImpact` with
its sign kept. `created_at` and `detected_at` SHALL copy `detectionDate`
when set. Type, metric, and dimensions SHALL be copied. Deviation SHALL
be copied when finite. `deviation_unit` SHALL stay empty.

#### Scenario: Name then description

- **WHEN** an anomaly has name `Spike` and description `cpu`
- **THEN** the recommendation description is `Spike: cpu`

#### Scenario: Cost impact keeps its sign

- **WHEN** an anomaly's `costImpact` is negative
- **THEN** `impact.estimated_savings` is that amount after minor-unit
  rounding and is still negative

#### Scenario: Deviation has no invented unit

- **WHEN** an anomaly includes a finite `metrics.deviation` and no unit
- **THEN** `anomaly.deviation` is that value and `deviation_unit` is empty

### Requirement: Omit an anomaly the validator would reject

The plugin SHALL omit an anomaly instead of inventing a value when
`startDate` is absent, `endDate` is before `startDate`, `costImpact` is
not finite, the id is empty, or no dimension survives the metadata
limits. `window_start` SHALL be `startDate` at 00:00 UTC. `window_end`
SHALL be set only when `endDate` is strictly after that instant.

#### Scenario: Missing start date

- **WHEN** an anomaly has no `startDate`
- **THEN** that anomaly is absent from the response

#### Scenario: Same-day end

- **WHEN** `startDate` and `endDate` are the same calendar day
- **THEN** the recommendation is returned with `window_start` set and
  `window_end` unset

#### Scenario: No usable dimension

- **WHEN** every dimension key or value fails the metadata limits
- **THEN** that anomaly is absent from the response

#### Scenario: Negative window sum

- **WHEN** a detail series sums to a negative expected or observed cost
- **THEN** `expected_cost` and `observed_cost` are unset and the sign is
  not flipped

#### Scenario: Over-long type

- **WHEN** `type` is longer than 128 bytes
- **THEN** `anomaly_type` is empty and the anomaly is still returned when
  its window and dimensions are valid

### Requirement: Cap anomaly detail calls

The plugin SHALL fetch detail for the top N visible anomalies by
`costImpact` (highest first, then id ascending). N SHALL default to 10
and SHALL be a positive `anomalyDetailLimit`. Those sums SHALL use
`timeSeries` points from `startDate` through `endDate` inclusive, or on
or after `startDate` when `endDate` is absent, rounded to the minor unit.
Other anomalies SHALL omit expected and observed cost.

#### Scenario: Detail stops at N

- **WHEN** more than N visible anomalies have a `startDate` and
  `anomalyDetailLimit` is N
- **THEN** the plugin calls detail N times, for the N highest
  `costImpact` values, and the remaining anomalies have no expected or
  observed cost

#### Scenario: Sum stays inside the date window

- **WHEN** a detail series has points before `startDate` and points on
  the window dates
- **THEN** `expected_cost` and `observed_cost` sum only the points on the
  window dates

### Requirement: Dismiss an anomaly in process only

`excluded_recommendation_ids`, `include_dismissed`, and in-process
dismissal SHALL apply to `flexera-anomaly:` ids the same way they apply
to Optima ids. `DismissRecommendation` for a `flexera-anomaly:` id SHALL
record that id in process and SHALL NOT call Flexera.

#### Scenario: Dismissal makes no Flexera write

- **WHEN** `DismissRecommendation` is called with a `flexera-anomaly:` id
- **THEN** the id is omitted from a later `GetRecommendations` unless
  `include_dismissed` is true, and no Flexera status update is sent

#### Scenario: Excluded anomaly id

- **WHEN** `excluded_recommendation_ids` contains a `flexera-anomaly:` id
- **THEN** that anomaly is omitted even if `include_dismissed` is true

### Requirement: Page the mixed visible rows

The plugin SHALL page Optima rows and anomalies together with the
existing offset `page_token`. Optima rows SHALL keep their current order.
Anomalies SHALL follow them, ordered by `costImpact` descending and then
id ascending. `next_page_token` SHALL be the next offset when rows
remain, and empty on the last page.

#### Scenario: Offset walks a mixed page

- **WHEN** the visible list has Optima rows and anomalies and `page_size`
  is smaller than that list
- **THEN** the first page and the page at `next_page_token` do not repeat
  or skip a visible row, and a further page token is empty once the list
  is exhausted

### Requirement: Call Bill Analysis v2 through the shared client

Anomaly index and detail SHALL use the shared Flexera client and its
retry helper. The index SHALL be the v2 anomalies POST with metric
`EffectiveCost`, a trailing 90-day window, and sort `costImpact`
descending. Detail SHALL be the v2 anomaly GET. The plugin SHALL NOT call
`/anomalies/report`. HTTP 429 and 5xx SHALL be retried. Other 4xx
responses SHALL NOT. Token material SHALL be redacted.

#### Scenario: Retry and redaction

- **WHEN** the anomaly index returns HTTP 429 and then HTTP 200
- **THEN** the client retries and the success path does not include a
  refresh token, client secret, or bearer token from an error body

#### Scenario: Client error is not retried

- **WHEN** anomaly detail returns HTTP 400
- **THEN** the client does not send a second request
