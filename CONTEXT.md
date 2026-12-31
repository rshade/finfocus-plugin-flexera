# Context

## Resource identity

`GetProjectedCost` matches `ResourceDescriptor.arn` and never the opaque `id`.
The filter is `costs/select` with `resource_id` equal to that `arn`. A
descriptor with no `arn` is not a service or account query.

`billing_detail` names the source (`costs/select`) and the scope
(`resource_id` equal to the descriptor `arn`). No rows is a zero for that
resource. It is not a service total.

A missing `arn`, and an unsupported type, return `FailedPrecondition` and do
not call Flexera. FinFocus core treats that as a miss and tries the next
plugin. A successful `$0` body does not.

Core behavior, read from `internal/engine/engine.go` in the sibling repo
`github.com/rshade/finfocus` (not modified):

- `getProjectedCostFromPlugin` returns the plugin error unchanged. An empty
  internal result list becomes `ErrNoCostData`, which is also an error.
- The `GetProjectedCost` loop (about line 1004) tries the next plugin when the
  call returns an error and that plugin's fallback flag is on. The default is
  on (`internal/config/routing.go`, `FallbackEnabled`).
- A non-nil result stops the chain (about line 1050), including a zero
  `CostPerMonth`. `mapProjectedProto` in `internal/proto/adapter.go` always
  builds a result from a successful plugin body.
- `InvalidArgument` is documented as not a fallback
  (`internal/config/routing.go`, lines 71-73). `FailedPrecondition` is not in
  that list. The engine loop does not special-case it, so it falls through.
- `Supports` cannot see a missing `arn`. `checkPluginSupports` sends provider,
  type, SKU, region, tags, and attributes, and
  `internal/proto/refs.go` `PrepareProjectedDescriptor` does not set `arn`.
  Declining projected cost in `Supports` would decline every resource.

The pinned `BillAnalysisReportRequestBody3` has a generic `filter`. It does
not say `forecasts/report` accepts `resource_id`. `costs/select` does. No live
Flexera call was made, so a single resource is not sent to `forecasts/report`.

## Verification

Issue #47 points at eight verification questions in this file. `CONTEXT.md`
was not on `origin/main`, so those questions are not recoverable from the
tree. The checks the issue names are answered here. A "yes" would have meant
a redesign.

- Re-read on this tree: `mapResourceDescriptorToID` is in
  `internal/server/flexera_server.go` and used to return
  `service/<vendor>/<service>` without reading `arn`. `costFilter` is in
  `internal/server/cost_query.go`. `GetProjectedCost` called `forecastMonthly`
  and then `GetActualCost` with that service id. That path is gone.
- No price Flexera did not report: no. The number is that `arn`'s own
  `costs/select` rows, or a decline. The old service forecast was a yes, and
  that is what this change removes. Empty history stays zero and says there
  were no rows.
- No live calls: no call was made. The `resource_id` filter on
  `forecasts/report` stays unverified.

## Open decision

`ROADMAP.md` on main has no Open Decisions section, so this note is here
instead of there.

Core's unary `GetProjectedCost` does not copy the cloud id onto
`ResourceDescriptor.arn`. Until it does, this plugin declines and another
plugin prices the resource. Do not filter on the opaque `id`, and do not
guess a tag key, to hide that gap.
