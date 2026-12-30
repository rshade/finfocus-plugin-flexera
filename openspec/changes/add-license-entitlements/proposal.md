# Add license entitlements

## Why

Core can show spare licenses only when a source reports them (#45,
rshade/finfocus#2384).

## What Changes

- Serve `LicenseEntitlementSourceService` from `finfocus-spec` v0.8, sourced
  from Flexera IT Asset Management.
- Read only. No license record is changed.

**Blocked** on spike #43: no confirmed product identifier. See `ROADMAP.md`.

## Capabilities

### New Capabilities

- `license-entitlements`: report owned, consumed, and available licenses.

## Impact

`internal/flexeraapi`, `internal/server`, `cmd`, `plugin.manifest.json`.
