## ADDED Requirements

### Requirement: Unknown products carry no lifecycle

The plugin SHALL return no lifecycle dates, and no call failure, for a product
and version that its source does not know.

#### Scenario: Version is not found

- **WHEN** a host asks for a product and version with no source record
- **THEN** the response carries no dates for that item
- **AND** the other items in the request are still answered

### Requirement: Source reports no price

The plugin SHALL NOT set a cost on a lifecycle it reports.

#### Scenario: Dates are found

- **WHEN** the source has dates for a product and version
- **THEN** the lifecycle names `flexera-technopedia` as its source
- **AND** it carries no monthly cost
