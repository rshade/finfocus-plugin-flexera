# Tasks

## 1. Resource-scoped projection

- [x] 1.1 Rewrite the projected-cost tests and `TestMapResourceDescriptorToID` so two `arn` values use different `resource_id` filters, an `id` is never a filter value, and a missing `arn` or unsupported type returns `FailedPrecondition` with no Flexera call. `billing_detail` must name `costs/select` and `resource_id`. Verify: `go test ./internal/server/ -count=1 -run 'TestMapResourceDescriptorToID|TestGetProjectedCost|TestProjectedCost'`. Break check: expecting a `service/` filter, or a zero-cost success with no `arn`, fails that run.
- [x] 1.2 Change `mapResourceDescriptorToID` and `GetProjectedCost` to project only through `GetActualCost` and `projectMonthly` on the descriptor `arn`. Do not call `forecasts/report`. Remove the unused forecast helpers. Give deadline tests an `arn` so they still reach the client. Verify: `go test ./internal/server/ -count=1`. Break check: a call to `ForecastReport` from `GetProjectedCost` fails the new tests.

## 2. Docs for the new scope

- [x] 2.1 Update README.md, CLAUDE.md, CONTEXT.md (Resource identity, including the core fallback and the note that would have gone in ROADMAP.md), and the projected-cost notes in TASKS.md. Verify: `rg -n "forecasts/report" README.md CLAUDE.md` no longer describes `GetProjectedCost` as a service forecast, and CONTEXT.md contains "Resource identity". Break check: a README line that still says every projected call uses `forecasts/report` fails that search.

## Workflow follow-up

- Archive `fix-projected-cost-resource-scope` with spec sync after the tasks pass.
- Run `make build`, `make test`, `go test -race ./...`, `make vet`, `make lint`, `make lint-markdown`, and `make spec-validate` before the commit.
