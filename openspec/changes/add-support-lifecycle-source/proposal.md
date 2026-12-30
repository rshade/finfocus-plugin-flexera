# Add a support lifecycle source

## Why

Core can show price jumps at end of support only when a source reports the
dates (#44, rshade/finfocus#2384).

## What Changes

- Serve `SupportLifecycleSourceService` from `finfocus-spec` v0.8, sourced from
  Flexera Technopedia.
- This replaces the field on projected-cost responses that #44 proposed: the
  spec chose a separate, price-free source service.

**Blocked** on spike #42. See `ROADMAP.md`.

## Capabilities

### New Capabilities

- `support-lifecycle`: report lifecycle dates for a product and version.

## Impact

`internal/flexeraapi`, `internal/server`, `cmd`, `plugin.manifest.json`.
