## 1. Spec & Schema

- [x] 1.1 OpenSpec deltas for notification + rule-management validated `--strict`
- [x] 1.2 Migration `000004_unify_channels` (channels + rule_channels + data backfill)
- [x] 1.3 Go models: `Channel`, `Rule.Channels` via join; remove `LarkConfig` association

## 2. Notifier

- [x] 2.1 Extract shared retry/backoff; add `Sender` interface
- [x] 2.2 Implement Teams Adaptive Card client (HTTP 2xx success)
- [x] 2.3 Dispatcher sends to all enabled rule channels (+ `lark_webhook` fallback)
- [x] 2.4 Wire executor/scheduler to load Channels and dispatch

## 3. API

- [x] 3.1 Channel service + handler CRUD / test / set-default
- [x] 3.2 Routes `/api/v1/channels` + `/lark-configs` alias
- [x] 3.3 Rule create/update/import accept `channel_ids` (compat `lark_config` name)

## 4. Frontend

- [x] 4.1 `channelApi` + Channels page/dialog with type select
- [x] 4.2 Route `/channels`, redirect `/lark-configs`, nav label
- [x] 4.3 Rule edit multi-select `channel_ids`

## 5. Verify

- [x] 5.1 `go test ./...`
- [x] 5.2 `docker compose up -d --build --force-recreate` + `/health`
- [x] 5.3 README + Obsidian hub line
