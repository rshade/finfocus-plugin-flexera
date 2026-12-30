## 1. Unblock

- [ ] 1.1 With the owner's go-ahead, record license attribute and entitlement responses. Verify: the recording holds no tenant data. Break check: a secret scan of it finds nothing.
- [ ] 1.2 Record in `design.md` which field identifies the product, or close #45. Verify: the field appears in the recording. Break check: two license names for one product map the same way.

## 2. Implement

- [ ] 2.1 Read attributes and entitlements through the shared retry helper. Verify: `go test ./internal/flexeraapi`. Break check: a second page is requested.
- [ ] 2.2 Serve the source. Verify: the SDK validators pass in `make test`. Break check: a record with no product is not returned.
