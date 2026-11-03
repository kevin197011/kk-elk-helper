## MODIFIED Requirements

### Requirement: Rule Creation

The system SHALL allow users to create new alert rules.

The system SHALL require the following fields:
- Rule name (unique, required)
- Index pattern (required)
- Query conditions (JSON array, required)
- Execution interval in seconds (required, default: 60)
- ES data source configuration (optional)
- Notification channel IDs (optional, zero or more channels via `channel_ids`)
- Legacy `lark_webhook` URL (optional fallback when no channels are bound)
- Description (optional)
- Enabled status (default: true)

#### Scenario: Create rule with all fields
- **WHEN** a user provides all required fields with valid values
- **THEN** the rule is created and saved to database
- **AND** a unique ID is assigned
- **AND** the rule is returned in the response

#### Scenario: Create rule with channels
- **WHEN** a user creates a rule with `channel_ids` referencing existing channels
- **THEN** `rule_channels` rows are created for each ID
- **AND** the rule response includes the bound channels

#### Scenario: Create rule with duplicate name
- **WHEN** a user attempts to create a rule with an existing name
- **THEN** the system returns HTTP 409 Conflict
- **AND** an error message indicates the name is already taken

#### Scenario: Create rule with invalid query
- **WHEN** a user provides invalid JSON for query conditions
- **THEN** the system returns HTTP 400 Bad Request
- **AND** validation error details are provided

### Requirement: Rule Update

The system SHALL allow users to update existing rules.

The system SHALL validate all fields before saving.

The system SHALL preserve rule statistics (run_count, alert_count, last_run_time) during update.

Updated rules SHALL take effect on next scheduled execution without service restart.

Updating `channel_ids` SHALL replace the rule's channel bindings.

#### Scenario: Update rule configuration
- **WHEN** a user updates rule fields (name excluded, if name change creates conflict)
- **THEN** the rule is updated in database
- **AND** changes take effect on next scheduler run

#### Scenario: Update rule channels
- **WHEN** a user updates `channel_ids` on a rule
- **THEN** previous `rule_channels` rows are replaced with the new set

#### Scenario: Update rule name to existing name
- **WHEN** a user attempts to change rule name to an existing name
- **THEN** the system returns HTTP 409 Conflict
- **AND** the rule name is not changed

### Requirement: Rule Cloning

The system SHALL allow users to clone existing rules.

The cloned rule SHALL inherit all configuration from the original rule, including channel bindings.

The cloned rule SHALL have a new name provided by the user.

The cloned rule SHALL inherit the enabled/disabled status from the original rule.

The cloned rule SHALL have reset statistics (run_count=0, alert_count=0, last_run_time=null).

#### Scenario: Clone rule
- **WHEN** a user clones a rule with a new name
- **THEN** a new rule is created with all fields copied
- **AND** channel bindings are copied
- **AND** the new rule has the provided name
- **AND** statistics are reset to zero
- **AND** enabled status matches the original rule

#### Scenario: Clone rule with duplicate name
- **WHEN** a user attempts to clone a rule with an existing name
- **THEN** the system returns HTTP 409 Conflict
- **AND** the clone operation is aborted

## ADDED Requirements

### Requirement: Rule Channel Binding Compatibility

The system SHALL accept legacy import/create payloads that reference a Lark config by name (`lark_config.name`) and resolve them to a channel by name.

Resolved legacy Lark names SHALL bind via `rule_channels`.

#### Scenario: Import rule with lark_config name
- **WHEN** an imported rule includes `lark_config.name` matching an existing channel
- **THEN** the rule is bound to that channel
- **AND** no error is returned for the legacy field
