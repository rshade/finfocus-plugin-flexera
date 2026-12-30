## 1. Unblock

- [ ] 1.1 With the owner's go-ahead, record one `software_technopedia_lifecycle` response. Verify: the recorded file holds no tenant data. Break check: a secret scan of it finds nothing.
- [ ] 1.2 Confirm lookup by product and version, and record the field names in `design.md`. Verify: each mapped field appears in the recording. Break check: a field absent from it is not mapped.

## 2. Implement

- [ ] 2.1 Add the query to `internal/flexeraapi` through the shared retry helper. Verify: `go test ./internal/flexeraapi`. Break check: an HTTP 429 test fails without the helper.
- [ ] 2.2 Serve the source and advertise the capability. Verify: `make test`. Break check: the unknown-product test fails if an error is returned.
