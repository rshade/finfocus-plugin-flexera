# Proposal

## Why

`GetProjectedCost` maps every supported type to `service/<vendor>/<service>` and
forecasts that whole service. Two instances of one type get the same number, so
a stack total counts the service once per resource (issue #47).

## What Changes

- Project a descriptor only from its `arn`, using that resource's `costs/select`
  history. Never filter on the opaque `id`, and never on the service.
- **BREAKING**: a descriptor with no `arn`, and an unsupported type, return
  `FailedPrecondition` instead of a service-wide forecast or a `$0` success.
  FinFocus core treats that error as a miss and tries the next plugin. A `$0`
  success does not.
- `billing_detail` names the source (`costs/select`) and the scope
  (`resource_id` equal to the descriptor `arn`).
- Do not call `forecasts/report` for one resource. The pinned client types do
  not say that endpoint accepts a `resource_id` filter.

## Capabilities

### New Capabilities

- `projected-cost`: how `GetProjectedCost` chooses the billed resource, what it
  declines, and what `billing_detail` reports.

### Modified Capabilities

None. `plugin-launch` is unchanged.

## Impact

`internal/server` (`GetProjectedCost`, `mapResourceDescriptorToID`, and the
projected-cost tests). README.md, CLAUDE.md, CONTEXT.md, and the projected-cost
notes in TASKS.md. No client, manifest, or dependency change. No live Flexera
call.
