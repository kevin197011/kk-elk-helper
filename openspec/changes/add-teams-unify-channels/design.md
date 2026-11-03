## Context

Notification is Lark-only (`lark_configs`, single FK on rules). Need Teams webhook and true multi-channel binding without forking a second config stack.

## Goals / Non-Goals

- Goals: unified `channels` resource; Teams Adaptive Card; N channels per rule; migrate existing Lark data/IDs; SPA `/channels`
- Non-Goals: encrypt secrets; Slack/email; remove `lark_webhook`; rename ES routes

## Decisions

- **Decision: `channels.type` enum `lark|teams`** — one table, one CRUD; type picks sender.
- **Decision: `rule_channels` join** — fulfills multi-channel spec; backfill from `lark_config_id`.
- **Decision: preserve channel IDs on migrate** — insert with same `id` from `lark_configs` so bindings survive.
- **Decision: Teams success = HTTP 2xx** — Incoming Webhook/Workflows do not return Lark `code==0`.
- **Decision: keep `/lark-configs` API alias one release** — same handlers; SPA redirects to `/channels`.
- **Decision: `lark_webhook` fallback** — if no join rows, treat as single Lark URL (legacy).

## Alternatives considered

- Mirror `teams_configs` beside Lark — rejected (API/UI duplication).
- Single `channel_id` on rule — rejected (user chose multi-bind / matches existing multi-channel requirement).

## Risks / Trade-offs

- Dual API paths briefly → document alias; remove next release if unused.
- Import JSON with `lark_config` name → resolve to channel by name (`type=lark` preferred, else any name match).

## Migration Plan

1. Create `channels` + copy rows with `type='lark'` (same IDs).
2. Create `rule_channels`; backfill from `rules.lark_config_id`.
3. Drop `rules.lark_config_id` FK/column and `lark_configs`.
4. Rollback: reverse migration restores `lark_configs` from `channels WHERE type='lark'`.
