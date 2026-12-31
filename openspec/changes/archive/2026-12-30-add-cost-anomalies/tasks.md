# Tasks

## 1. Anomaly client

- [x] 1.1 Add `AnomaliesIndex` and `AnomalyDetails` on `flexeraapi.Client`, both through `doWithRetry`, with fake-server tests for a 429-then-200 index, a non-retried 400 detail, and redacted error bodies. Verify: `go test ./internal/flexeraapi/ -count=1 -run 'TestAnomal|TestNewRoutesOptima'`. Break check: a second request after HTTP 400, or a secret left in the error string, fails that run.

## 2. Recommendation mapping

- [x] 2.1 Add config `includeAnomalies` / `FLEXERA_INCLUDE_ANOMALIES` and `anomalyDetailLimit` / `FLEXERA_ANOMALY_DETAIL_LIMIT` (default 10). Wire them onto the server from `main`. Verify: `go test ./internal/flexera/ -count=1 -run TestLoadConfig`. Break check: an env value that does not override the file fails that test.
- [x] 2.2 Return mapped anomalies from `GetRecommendations` only when config or `filter.category` asks for them. Cover the mapping, the skip rules, the detail cap, dismissal with no status update, and stable mixed paging with the fake client. Verify: `go test ./internal/server/ -count=1 -run 'TestGetRecommendations|TestAnomal|TestDismiss'`. Break check: a plain `GetRecommendations` that calls the anomaly index, a detail call past N, or a Flexera status update for a `flexera-anomaly:` id fails that run.

## 3. Docs

- [x] 3.1 Describe the option, the 90-day `EffectiveCost` index, and the N+1 detail cost in README.md, CLAUDE.md, `config.example.yaml`, and `plugin.manifest.json`. Note the anomaly behavior in TASKS.md. Verify: `rg -n "includeAnomalies|FLEXERA_INCLUDE_ANOMALIES|anomalyDetailLimit" README.md CLAUDE.md config.example.yaml plugin.manifest.json`. Break check: a README that still says `GetRecommendations` is only the Optima index fails that search.

## Workflow follow-up

- Archive `add-cost-anomalies` with spec sync after the tasks pass.
- Run `make build`, `make test`, `go test -race ./...`, `make vet`, `make lint`, `make lint-markdown`, and `make spec-validate` before the commit.
