# projected-cost Specification

## Purpose

Defines which resource `GetProjectedCost` bills, when it declines, and how
`billing_detail` names the source and the scope of the number.

## Requirements

### Requirement: Project one resource by its arn

`GetProjectedCost` SHALL project a supported descriptor from that descriptor's
`arn` only. The query SHALL filter `costs/select` with `resource_id` equal to
the `arn`. It SHALL NOT send the descriptor `id`. It SHALL NOT call
`forecasts/report` for that resource.

#### Scenario: Two arns of one type

- **WHEN** two descriptors of one supported type carry different `arn` values
- **THEN** each projection filters `resource_id` on its own `arn`

#### Scenario: Id is not a filter

- **WHEN** a descriptor sets both `id` and `arn`
- **THEN** the filter value is the `arn` and not the `id`

#### Scenario: Id alone is not queried

- **WHEN** a descriptor sets `id` and no `arn`
- **THEN** the plugin does not send that `id` as a filter value

### Requirement: Decline when there is no resource to bill

`GetProjectedCost` SHALL return `FailedPrecondition`, and SHALL NOT query
Flexera, when the descriptor has no `arn` or the type is not supported. It
SHALL NOT return a successful zero cost for either case.

#### Scenario: No arn

- **WHEN** a supported descriptor has no `arn`
- **THEN** the response is `FailedPrecondition` and no forecast or cost query is sent

#### Scenario: Unsupported type

- **WHEN** the resource type is not supported
- **THEN** the response is `FailedPrecondition` and the cost is not reported as zero

### Requirement: Billing detail names source and scope

A successful projection SHALL set `billing_detail` to name `costs/select` and
the `resource_id` scope. An empty history SHALL stay a projection of that same
scope and SHALL say that no rows were returned.

#### Scenario: History exists

- **WHEN** `costs/select` returns rows for the descriptor `arn`
- **THEN** `billing_detail` names `costs/select` and `resource_id`

#### Scenario: No rows

- **WHEN** `costs/select` returns no rows for the descriptor `arn`
- **THEN** the monthly cost is 0 and `billing_detail` names that `resource_id` scope and the absence of rows
