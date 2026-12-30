# Roadmap

## ITAM and lifecycle cost (rshade/finfocus#2384)

The spec work is done: `finfocus-spec` v0.8 defines
`SupportLifecycleSourceService`, `LicenseEntitlementSourceService`, and
`VulnerabilitySourceService`. What remains here depends on what Flexera
returns. Verdicts were recorded on 2026-12-30 from the generated types in
`unified-go-client` `b1dc00e`. No live Flexera call was made.

### Spike #42: Technopedia lifecycle dates

**Verdict: parked (owner decision, 2026-12-30).** To revisit, record one live
query, with the owner's go-ahead.

- IT Visibility query creation accepts only `queryName`. Values include
  `software_technopedia_lifecycle` and `software_technopedia_versions`.
  There is no product or version filter.
- The client does not type the result rows, so field names and date formats
  are unknown.
- The Risk API's asset statistics filter by manufacturer, product, and
  version, but cover the organization's own assets and return an untyped body.
- Unknown: lookup without inventory, coverage of RDS, EKS, AKS, and Redis
  versions, and whether Technopedia needs its own entitlement. Public Flexera
  documentation was not checked.

Gates #44.

### Spike #43: license position

**Verdict: parked (owner decision, 2026-12-30)** until a product identifier is
confirmed.

- The IT Asset Management (FNMS) API has license entitlements with `total`,
  `consumed`, and `available`, and license attributes with `publisher`,
  `edition`, `licenseName`, `licenseType`, and `quantities`.
- Neither has a product field. `GetLicenseEntitlements` requires one, and
  deriving it from a license name would be a guess.
- There is no license metric field. The spec allows an unspecified metric, so
  this alone does not block.
- No Cloud License Management (bring-your-own-license in cloud) path was
  found in the client.

To revisit: read one tenant's license attributes and check whether any field
identifies the product reliably. Gates #45.
