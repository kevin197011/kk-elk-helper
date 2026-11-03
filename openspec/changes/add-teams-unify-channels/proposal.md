# Change: Unify Notification Channels + Teams Webhook

## Why

告警通知目前只支持飞书/Lark（`lark_configs` + 单 `lark_config_id`）。需要支持 Microsoft Teams Incoming Webhook / Workflows，并兑现既有 spec 中「每规则多渠道」能力。继续堆 `teams_configs` 会让模型和 API 分裂；统一为 `channels(type)` 更干净。

## What Changes

### In scope

- 将 `lark_configs` 迁移为统一 `channels` 表，增加 `type`（`lark` | `teams`）
- 规则通过 `rule_channels` 绑定 **多个** 渠道；告警时向所有启用渠道发送
- 新增 Teams Adaptive Card 发送器；Lark 卡片格式保持不变
- API：`/api/v1/channels` CRUD + test；`/lark-configs` 兼容别名一版
- SPA：`/channels`；旧路径 `/lark-configs` 重定向
- 保留规则字段 `lark_webhook` 作为无绑定渠道时的 Lark URL 回退

### Out of scope

- `/es-configs` → `/sources` 重命名
- Webhook URL 落盘加密
- Slack / Email 等其它渠道类型
- 删除 `lark_webhook` 字段

## Impact

- Affected specs:
  - `specs/notification/spec.md`（MODIFIED + ADDED）
  - `specs/rule-management/spec.md`（MODIFIED）
- Affected code (expected):
  - `backend/internal/migrations/000004_*`
  - `backend/internal/models/`
  - `backend/internal/worker/notifier/`
  - `backend/internal/worker/executor/`, `scheduler/`
  - `backend/internal/service/`, `api/handlers/`, `api/routes/`
  - `frontend/src/` channels pages + rule edit + routes
  - `README.md`
