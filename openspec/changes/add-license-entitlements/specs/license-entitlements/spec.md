## ADDED Requirements

### Requirement: Unidentified licenses are not reported

The plugin SHALL report an entitlement only when its publisher and product are
identified by source fields, and SHALL NOT infer a product from a license name.

#### Scenario: License has no identifiable product

- **WHEN** a license record names no product
- **THEN** the plugin omits it from the response

### Requirement: Unknown quantities stay unset

The plugin SHALL leave `consumed` and `available` unset when the source does not
report them.

#### Scenario: Source omits consumption

- **WHEN** a record has a total and no consumed count
- **THEN** `owned` is the total and `consumed` is unset
