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

## Contract commitments (#40)

**Verdict: parked (2026-12-30).** Revisit when Flexera exposes a commitment
inventory. Bill Analysis cannot fill a valid FOCUS `ContractCommitment`.
No live Flexera call was made. Read from `finfocus-spec` v0.8.10 and
`unified-go-client` `b1dc00e`.

### What costs/select can fill

No `ContractCommitment` field is named on the select types. The strings
`commitment_id`, `commitment_name`, and `purchase_option` do not appear in
the module.

- `BillAnalysisSelectRequestBody.Dimensions` is `[]string` ("supported
  dimensions to return"). Metrics are also `[]string`.
- `BillAnalysisCostsSelect` decodes `BillAnalysisAnalyticsQueryResult.Rows`
  as `BillAnalysisRow`: `Dimensions map[string]string`,
  `Metrics map[string]float64`, and `Timestamp` ("timestamp of the data
  point").
- `BillAnalysisCostsDimensions` returns `BillAnalysisDimensionsResult` of
  `BillAnalysisDimensionsView` (`Id`, `Name`, `Type`). The catalog values
  are not in the generated types.

`pluginsdk.ValidateContractCommitment` is `ValidateContractCommitmentBase`
plus `validateFocus14Commitment`. Hosts apply the full function through
`ValidateGetContractCommitmentsResponse`. A row from select fails it:

- Base requires `contract_commitment_id` and `contract_id`. Both are absent
  from `BillAnalysisRow`.
- Base requires `billing_currency` unless the category is `USAGE`, and the
  category must be `SPEND` or `USAGE`. The row has neither. Org currency is
  the setting `BillAnalysisSettingIdCurrencyCode` (`currency_code`), not a
  commitment field.
- Base rejects a non-finite or negative cost or quantity. Zero is allowed.
  The metrics map is not a commitment cost or quantity.
- FOCUS 1.4 requires a JSON object in `contract_commitment_applicability`;
  a set benefit category, fulfillment interval, lifecycle status, model,
  offer category, payment interval, and payment model; a duration of
  "[positive integer] [unit]" in the largest whole unit;
  `contract_commitment_created` and `contract_commitment_last_updated`
  (updated not before created); `invoice_issuer_name`; and
  `service_provider_name`. None of these fields exist on the select row.
- Discount percentage is required when the benefit is `DISCOUNT` and must
  be unset when it is `AVAILABILITY`. Upfront percentage must be 0, 1, or
  strictly between 0 and 1, matching the payment model. All Upfront requires
  a One-Time interval. Full Period requires a Discontinuous model. None of
  those inputs exist.

Base does not require `contract_commitment_type`, a unit, a description, or
period bounds. That does not make a select row valid: `contract_id` and the
FOCUS 1.4 columns are still missing.

### Term dates

Not derivable. `BillAnalysisRow.Timestamp` is the cost point. The first and
last month a dimension value appears is observed usage, not the commitment
period. A commitment can start before first use, end after last use, or go
unused. Treating usage as the term would be a guess, which is not
acceptable. The period rule only rejects an end before its start when both
bounds are set. Leaving the bounds unset is what the validator allows.

### Other APIs in the unified client

No typed commitment inventory.

- Reallocation settings, not an inventory.
  `BillAnalysisCommitmentReallocationSettings` holds
  `BillAnalysisCommitmentReallocationSettingType`
  (`aws_reserved_instance`, `aws_savings_plan`, `azure_reservation`) and
  `BillAnalysisCommitmentReallocationSetting` (`bill_source`, `start_at` as
  the year-month the setting takes effect, `strategy` `effective_cost`).
- GraphQL is untyped. `GraphqlGraphqlQueryResponse.JSON200` and
  `GraphqlGraphqlTableSchemaResponse.JSON200` are `*interface{}`.
  `GraphqlTableSchemaRequestBody` has only `Query`. `GraphQLRequest` posts a
  raw body, and `GraphQLResponse` returns raw bytes.
- Recommendations are purchases to make, not commitments already owned.
  `OptimaRecommendationsRecommendationResultResponse` has
  `QuantityToPurchase` and a region described as the region in which to
  purchase. `OptimaRecommendationsRateReductionSavingsResponseBody` groups
  those recommendations by commitment type (`reserved_instance`,
  `savings_plan`), term (12 or 36 months), and payment type (`all_upfront`,
  `no_upfront`, `partial_upfront`).
- FinOps billing charge assignment is not an inventory.
  `FinopsBillingAzureCostAssignment.CommitmentDiscountType` is an optional
  string described as FOCUS `CommitmentDiscountType` from discovery when
  available. `FinopsBillingReservationReallocationSettings` and
  `FinopsBillingSavingsPlanReallocationSettings` are reallocation rules
  (a condition plus a revert flag).
- `IamContract` (`IamContractsIndex`) is an org capability grant: `id`,
  `initiator_org_id`, `target_org_id`, `title`, `status`, `created_at`,
  `updated_at`. It is not a cloud commitment.

Not kill. A cloud-provider plugin or a Spot Eco plugin
(rshade/finfocus#2382, still open) may be the right source later. This
client does not type that inventory either. Revisit this plugin only when
the generated client types a commitment inventory that includes a contract
id and the FOCUS 1.4 columns. Do not fill term dates from usage.
