# Design

## Context

See proposal.md for why. On this tree, `mapResourceDescriptorToID` returns
`service/<vendor>/<service>` and ignores `arn`. `GetProjectedCost` sends that
id to `forecasts/report`, then to `GetActualCost`. `costFilter` already turns
any other id into an equal filter on `resource_id`. `GetActualCost` already
splits the window and rounds currency. `projectMonthly` already turns those
rows into a monthly figure.

`BillAnalysisReportRequestBody3` has a generic `filter`. Its text does not say
`forecasts/report` accepts `resource_id`. `costs/select` does. No live call is
allowed, so the forecast endpoint stays unused for one resource.

FinFocus core (`internal/engine/engine.go`, `getProjectedCostFromPlugin` and
the loop in `GetProjectedCost`) tries the next plugin when the RPC returns an
error and fallback is enabled, which is the default. A successful body,
including a zero `CostPerMonth`, stops the chain. `Supports` is called without
`arn` (`PrepareProjectedDescriptor` and the Supports request in
`checkPluginSupports`), so a missing `arn` cannot be declined there.

## Goals / Non-Goals

**Goals:**

- One query path: descriptor `arn` → `GetActualCost` → `projectMonthly`.
- Decline with `FailedPrecondition` when there is no `arn` or the type is
  unsupported, before any Flexera call.
- Name source and scope in `billing_detail`.

**Non-Goals:**

- Teaching core to set `ResourceDescriptor.arn`. Unary projected requests do
  not set it today.
- Scope forecasts for an account or a service. A descriptor with no `arn` is
  not a scope query.
- Changing `GetActualCost` filter rules, the unified client, or `Supports`.

## Decisions

1. **History, not `forecasts/report`.** The pinned types do not show that
   `forecasts/report` accepts `resource_id`. Alternative: send the same filter
   to the forecast endpoint. Rejected until a recorded response shows the
   dimension is accepted.
2. **Match `arn`, never `id`.** `mapResourceDescriptorToID` returns the trimmed
   `arn`, or empty. Alternative: read `pulumi:arn` from tags. Rejected. Core's
   canonical field is `arn`, and the opaque `id` is often a URN.
3. **`FailedPrecondition` for both declines.** Same code the Kubernetes plugin
   uses when it cannot price, and not `InvalidArgument`. Core's routing notes
   say `InvalidArgument` does not fall through. A `$0` success does not fall
   through either, which is why the unsupported-type path changes with the
   no-arn path.
4. **Empty history stays `$0`.** That number is this resource's `costs/select`
   result, not the service. `billing_detail` says there were no rows.

## Risks / Trade-offs

- [Core does not set `arn` on unary `GetProjectedCost`] → This plugin declines
  and the next plugin prices the resource. Record that in CONTEXT.md. Do not
  guess a tag key.
- [Removing the service-wide forecast drops account-level projection] → Accepted.
  The acceptance criteria forbid a service forecast for one resource, and a
  descriptor does not name a separate scope.

## Migration Plan

Ship with the plugin. Callers that summed per-instance service forecasts will
see either a per-arn extrapolation or a decline. Rollback is the previous
binary.

## Open Questions

None that change the spec. Whether `forecasts/report` can filter `resource_id`
waits on a recorded response and a later change.
