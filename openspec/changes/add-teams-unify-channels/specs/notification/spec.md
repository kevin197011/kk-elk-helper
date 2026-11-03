## MODIFIED Requirements

### Requirement: Lark Config Creation

The system SHALL allow users to create notification channel configurations.

The system SHALL require the following fields:
- Name (unique, required)
- Type (`lark` or `teams`, required)
- Webhook URL (required, must be valid HTTP/HTTPS URL)

The system SHALL validate webhook URL format and channel type before saving.

#### Scenario: Create Lark channel
- **WHEN** a user creates a channel with type `lark` and a valid webhook URL
- **THEN** configuration is saved
- **AND** can be used in rule configurations

#### Scenario: Create Teams channel
- **WHEN** a user creates a channel with type `teams` and a valid webhook URL
- **THEN** configuration is saved
- **AND** can be used in rule configurations

#### Scenario: Create config with invalid URL
- **WHEN** a user provides invalid webhook URL format
- **THEN** system returns validation error
- **AND** configuration is not saved

#### Scenario: Create config with duplicate name
- **WHEN** a user attempts to create a channel with an existing name
- **THEN** system returns HTTP 409 Conflict
- **AND** error indicates name already exists

#### Scenario: Create config with invalid type
- **WHEN** a user provides a type other than `lark` or `teams`
- **THEN** system returns validation error
- **AND** configuration is not saved

### Requirement: Lark Config Update

The system SHALL allow users to update existing channel configurations.

The system SHALL validate new webhook URL and type before saving.

Updated configurations SHALL be used immediately for new notifications.

#### Scenario: Update webhook URL
- **WHEN** a user updates webhook URL in a channel
- **THEN** new URL is used for subsequent notifications
- **AND** change takes effect immediately

#### Scenario: Change channel type
- **WHEN** a user updates channel type from `lark` to `teams`
- **THEN** subsequent notifications use the Teams Adaptive Card format

### Requirement: Lark Config Deletion

The system SHALL allow users to delete channel configurations.

The system SHALL prevent deletion if the channel is referenced by any rules via `rule_channels`.

#### Scenario: Delete unused config
- **WHEN** a user deletes a channel not used by any rules
- **THEN** configuration is deleted successfully

#### Scenario: Delete config in use
- **WHEN** a user attempts to delete a channel used by rules
- **THEN** system prevents deletion
- **AND** returns error indicating config is in use

### Requirement: Notification Testing

The system SHALL provide a test endpoint to send test notifications for a channel.

The test endpoint SHALL send a sample message using the channel type-specific format.

The test endpoint SHALL return success/failure status.

#### Scenario: Test successful Lark notification
- **WHEN** a user tests a `lark` channel with a valid webhook
- **THEN** test message is delivered to Lark/Feishu
- **AND** system returns success status

#### Scenario: Test successful Teams notification
- **WHEN** a user tests a `teams` channel with a valid webhook
- **THEN** test Adaptive Card is delivered to Teams
- **AND** system returns success status

#### Scenario: Test notification failure
- **WHEN** a user tests a channel with an invalid webhook URL
- **THEN** system returns error status
- **AND** provides detailed error message

### Requirement: Lark Message Format

The system SHALL format Lark channel alert messages as Lark Interactive Cards.

The message SHALL include:
- Alert title with emoji indicator
- Rule name
- Time range and alert count
- Index name
- Log summary (first 3 entries) in structured format

The system SHALL extract key fields based on log type automatically.

#### Scenario: Format nginx alert message
- **WHEN** alert contains nginx logs and channel type is `lark`
- **THEN** message includes: @timestamp, request (URL path), cf_ray, response_code
- **AND** response_code is highlighted in red
- **AND** cf_ray shows "-" if missing

#### Scenario: Format java alert message
- **WHEN** alert contains java application logs and channel type is `lark`
- **THEN** message includes: module, node_ip, message, @timestamp
- **AND** fields are displayed in card format

### Requirement: Lark Config List

The system SHALL provide an endpoint to list all channel configurations at `/api/v1/channels`.

The list SHALL include channel type and usage count (number of rules using each channel).

The list endpoint MAY omit full webhook URL values for security; detail/test flows that need the URL SHALL load by ID.

Legacy path `/api/v1/lark-configs` SHALL remain as a compatibility alias to the same handlers for one release.

#### Scenario: List all channels
- **WHEN** a user requests the channel list
- **THEN** system returns all configurations including type
- **AND** each config shows usage count

#### Scenario: Legacy alias
- **WHEN** a client calls `/api/v1/lark-configs`
- **THEN** the same channel list behavior is returned

### Requirement: Multiple Notification Channels

The system SHALL support binding multiple channels per rule via `rule_channels`.

Channels MAY mix types (`lark` and `teams`) on the same rule.

The system SHALL send notifications to all enabled bound channels when an alert is generated.

When a rule has no bound channels but has a legacy `lark_webhook` URL, the system SHALL send a single Lark notification to that URL.

#### Scenario: Rule with multiple channels
- **WHEN** a rule is configured with multiple channels
- **THEN** notifications are sent to all enabled webhooks
- **AND** each notification is attempted independently

#### Scenario: Mixed channel types
- **WHEN** a rule binds one `lark` and one `teams` channel
- **THEN** both Lark card and Teams Adaptive Card are sent

#### Scenario: Legacy webhook fallback
- **WHEN** a rule has empty channel bindings but non-empty `lark_webhook`
- **THEN** a Lark notification is sent to that URL

## ADDED Requirements

### Requirement: Teams Message Format

The system SHALL format Teams channel alert messages as Adaptive Cards posted to the channel webhook URL.

The Adaptive Card SHALL include:
- Alert title
- Rule name
- Time range and alert count
- Index name
- Log summary (first few entries) with key fields extracted by log type

A Teams send SHALL be treated as successful when the HTTP response status is 2xx (body may be empty or `1`).

#### Scenario: Send Teams Adaptive Card
- **WHEN** an alert is dispatched to a `teams` channel
- **THEN** the webhook receives an Adaptive Card JSON payload
- **AND** HTTP 2xx is treated as success

#### Scenario: Teams nginx field extraction
- **WHEN** alert contains nginx logs and channel type is `teams`
- **THEN** summary includes timestamp, request path, and response code when present
