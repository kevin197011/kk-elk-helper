# KKELK — ES 日志告警

> 需求文档版本：v0.6.0  
> 最后更新：2026-12-11  
> 状态：**可运行**。角色 `admin`/`operator`/`viewer`；信封 `{items}`；embed MCP + OpenAPI。  
> 目录：`kkelk/`  
> 宿主机端口：**8096**（单二进制，容器内 `:8080`）  
> REST：[docs/API.md](../../docs/API.md) · 技术栈：[docs/STACK.md](../../docs/STACK.md) · OIDC：[docs/OIDC-RP.md](../../docs/OIDC-RP.md)

---

## 1. 背景与目标

### 1.1 背景

运维在 Elasticsearch 上查错误/慢请求/业务关键字，规则散在脚本和 Kibana。KKELK（历史名 ELK Helper）把**规则、调度、告警历史、Webhook 推送**收成控制台。

### 1.2 目标

1. 登记多个 ES 数据源（多节点、TLS、连通测试）
2. 规则：查询条件 + 间隔 + 启用；改完立即参与调度
3. Worker 周期跑规则，命中则推 Webhook（飞书/Lark、Teams）并落告警历史
4. 本地登录 + **多 IdP** OIDC（平台例外路径）
5. 规则 JSON 导入导出；列表页 Modal 新建/编辑

### 1.3 非目标

| 编号  | 非目标                                                            |
| ----- | ----------------------------------------------------------------- |
| NG-01 | 不托管 ES / Kibana 集群                                           |
| NG-02 | 不做 PromQL / VictoriaMetrics（那是 KKInsight）                   |
| NG-03 | ~~本期不做 embed MCP~~（2026-08-27 已落地，见 FR-MCP-01）         |
| NG-04 | ~~不做 `@kkcore/web` 整页替换~~（2026-08-26 已落地，见 FR-UI-02） |

### 1.4 与 KKInsight 边界

| 产品          | 职责                                |
| ------------- | ----------------------------------- |
| **kkelk**     | ES 日志规则 + Worker + Webhook 历史 |
| **kkinsight** | Prom/VM/ES 告警治理引擎（独立产品） |

---

## 2. 用户与权限

| 角色         | 说明                                                |
| ------------ | --------------------------------------------------- |
| **admin**    | 用户、SSO provider、清理任务，以及全部写操作        |
| **operator** | 规则 / 数据源 / 渠道 / 告警写操作；不能管用户与 SSO |
| **viewer**   | 只读                                                |

约束：至少保留一名 admin。本地可改密；SSO 用户去对应 IdP。

落库角色只允许这三档。入站兼容 `user`→`viewer`、`editor`→`operator`（`oidcrp.IdentityAliases()`）。迁移 `003_roles.sql` 把旧 `user` 改成 `viewer`。

### 2.1 认证

> **平台 OIDC RP 契约**：[docs/OIDC-RP.md](../../docs/OIDC-RP.md) · [KKSSO 接入](../kksso/docs/INTEGRATION.md) · `kkcore/go/pkg/oidcrp`。本产品**多 IdP 例外**：路径 `/api/v1/auth/sso/oidc/:id/{login,callback}`；每个 provider 仍用 `oidcrp.Client`。
>
> **对接要点**（每个 provider）：Scopes 不含 `offline_access`。登出只清本站会话——IdP `end_session` 清不掉。改密走本地账号；SSO 用户去对应 IdP。

| 编号       | 需求       | 验收标准                                                                        |
| ---------- | ---------- | ------------------------------------------------------------------------------- |
| FR-AUTH-01 | 本地登录   | JWT；bootstrap `admin`                                                          |
| FR-AUTH-02 | 改密       | `POST /api/v1/auth/change-password`；SSO 400；`/auth/me` 带 `auth_type`         |
| FR-AUTH-03 | 多 IdP     | admin CRUD providers；secret 落库加密                                           |
| FR-RBAC-01 | 控制台角色 | `/roles` CRUD；系统角色不可删；`users.role`=角色 code                           |
| FR-RBAC-02 | 授权矩阵   | `/authorizations`；`role_permissions`；`GET /permissions` 目录                  |
| FR-RBAC-03 | 权限门禁   | Actor.Permissions；`admin`=`*`；用户/角色/设置 API `requirePerm`                |
| FR-AUTH-04 | 角色映射   | `ResolveLocalRoleMapped` + `DefaultLadder` + `IdentityAliases`；无匹配 `viewer` |

---

## 3. 功能需求

| 编号        | 需求       | 验收标准                                                                                                                                                        |
| ----------- | ---------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| FR-DS-01    | 数据源     | 多 ES；节点分号分隔；TLS / skip verify；连通测试；默认源                                                                                                        |
| FR-RULE-01  | 规则 CRUD  | 操作符与 AND/OR；名称唯一；启用后进调度                                                                                                                         |
| FR-RULE-02  | 编辑 UI    | 列表页 Modal；`/rules/new`、`/rules/:id/edit` 回 `/rules`                                                                                                       |
| FR-RULE-03  | 导入导出   | JSON；去重/更新                                                                                                                                                 |
| FR-RULE-04  | 保存前测试 | 试跑查询条件                                                                                                                                                    |
| FR-ALERT-01 | Worker     | 间隔调度；独立 goroutine；失败重试                                                                                                                              |
| FR-ALERT-02 | 推送       | 多 Webhook（飞书/Lark + Teams Workflows/Office）；按 URL 自动选载荷；日志摘要；告警历史可筛                                                                     |
| FR-CHAN-01  | 统一渠道   | `channels` 表带 `type`（`lark`/`teams`，未填按 URL 推断）；`/api/v1/channels` CRUD + 测试 + 设默认；被规则引用不可删                                            |
| FR-CHAN-02  | 多渠道规则 | 规则 `channel_ids` 多选（`rule_channels`）；命中推送到全部启用渠道，至少一个成功即 `sent`；无渠道时回退 `lark_webhook`；导入兼容旧 `lark_config_id`             |
| FR-CHAN-03  | 旧库升级   | `006_channels.sql` 幂等：kkelk 旧库（`lark_configs` + `rules.lark_config_id`）与 ELK Helper 000004 前后的库都收敛到 `channels` + `rule_channels`，ID 与绑定不丢 |
| FR-UI-01    | 概览       | 周期刷新（约 5 分钟）；侧栏命名与平台一致（概览 / XX管理 / 系统设置）                                                                                           |
| FR-UI-02    | 控制台栈   | React 19 + RR7 + Vite 8 + `@kkcore/web`；无 antd / react-query                                                                                                  |
| FR-API-01   | 信封       | 列表 `{items}` / `WriteList`；单资源裸对象；错误 `apiresponse.WriteError`                                                                                       |
| FR-MCP-01   | embed MCP  | `GET /mcp` SSE + `./kkelk mcp` stdio；`internal/mcp/routes.go` 1:1 受保护 REST                                                                                  |
| FR-DOC-01   | OpenAPI    | 嵌入 `openapi.json`；`GET /api/v1/openapi.json` + `GET /api/docs`                                                                                               |

---

## 4. 非功能

- 列表不带全量 logs；详情限制条数
- JWT 默认 7d（`sessionjwt.DefaultTTL`）
- 迁移：sqlx 嵌入 SQL；旧 golang-migrate 表自动改名，已有 `es_configs` 只盖戳不重跑 `001`

---

## 5. 架构概览

```
浏览器 → 单二进制 KKELK (:8080, 宿主机 8096)
  chi + 嵌入 SPA (@kkcore/web)
      → PostgreSQL（规则 / 告警 / 用户 / SSO）
      → Elasticsearch（查询）
      → Worker → Webhook
```

单实例。OIDC state cookie。目录：`backend/cmd/kkelk` + `internal/{api,db,store,service,worker}` + `frontend/`。

---

## 6. 数据模型（摘要）

用户、SSO providers、ES 数据源、规则、告警历史、通知渠道。字段以迁移为准。

---

## 7. API 摘要

认证、规则、数据源、通知渠道（`/api/v1/channels`，旧 `/api/v1/lark-configs` 已删；SPA 书签 `/lark-configs` → `/channels`）、告警、用户、SSO admin。OpenAPI / 路由以代码为准。健康检查：`GET /health`。

---

## 8. 部署与运维

| 项           | 说明                                                                  |
| ------------ | --------------------------------------------------------------------- |
| 宿主机       | **8096**（`KKELK_PORT`）；容器 `LISTEN_ADDR=:8080`                    |
| 前端         | 嵌入 Go 二进制，不再单独起 Node/nginx                                 |
| Compose      | `kkelk` + `kkelk-postgres` + `kkelk-elasticsearch`                    |
| Postgres     | 默认 17；旧 PG16 卷设 `POSTGRES_IMAGE=postgres:16-alpine`，勿清卷     |
| 镜像仓       | `kk-elk-helper` 由其 `scripts/sync_kkelk.py` 从本目录同步，勿在那边改 |
| 默认账号     | `admin` / `admin123`（仅开发）                                        |
| MCP          | `GET /mcp` SSE；`kkelk mcp` stdio；Cursor `KKELK_*`                   |
| 生产 Compose | `docker-compose.prod.yml` → `kevin197011/kkelk`                       |

勿把宿主机 API 再默认成 8080（与 kksso 冲突）。旧 `.env` 若设 `BACKEND_PORT` 当宿主机端口，改为 `KKELK_PORT`。

---

## 9. 安全与已知风险

| 风险             | 缓解                                                                                                    |
| ---------------- | ------------------------------------------------------------------------------------------------------- |
| 默认口令         | 生产改 `ADMIN_PASSWORD` / `SESSION_SECRET`                                                              |
| `ES_SKIP_VERIFY` | 仅内网自签                                                                                              |
| Webhook SSRF     | 渠道与规则 URL 保存时校验；发送和测试连接按解析后的地址拒绝本机、内网、链路本地和云元数据，不跟随重定向 |

---

## 10. 测试验收

- [x] `cd kkelk/backend && go test ./...`（含 Teams URL 识别 / Adaptive Card·MessageCard 载荷 / 发送 2xx）
- [x] `cd kkelk/frontend && npx tsc --noEmit`
- [x] Compose：`docker compose up -d --build --force-recreate`；`GET /health` `/ready` 200；控制台 8096 登录 + 规则 + 用户
- [x] 本地登录；UserMenu 有「修改密码」
- [x] 规则 Modal 新建/编辑，不再进全页编辑路由
- [x] 角色梯子 admin/operator/viewer；`user`→`viewer` 迁移
- [x] API `{items}` / 裸对象 / `WriteError`
- [x] `GET /api/docs` + `GET /api/v1/openapi.json`
- [x] `GET /mcp` + `kkelk mcp`
- [x] 渠道：`go test ./internal/worker/notifier/ ./internal/service/...`（多渠道派发 / 部分失败算 sent / 回退 webhook / 类型推断）
- [x] 旧库升级：`DATABASE_URL=… go test -tags=integration -run TestMigrateChannels ./internal/db/`（kkelk 005、ELK Helper 000003、000004 三种起点；只连临时库）
- [x] 浏览器：`/lark-configs` 跳 `/channels`；新建 Teams 渠道；规则多选两个渠道后 Webhook 输入隐藏

---

## 11. 变更记录

只留近窗。更早版本（含决策/验证）在 [HISTORY.md](HISTORY.md)，不要贴回本文件。

| 版本   | 日期       | 说明                                                                                                                                                       |
| ------ | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| v0.6.0 | 2026-12-11 | 统一通知渠道（对齐 ELK Helper `586b0d8`）：`channels` + `type`、规则多渠道 `rule_channels`；API `/lark-configs` → `/channels`；`006_channels.sql` 升级旧库 |
| v0.5.3 | 2026-11-08 | OpenAPI 与路由对齐（`servers` 为 `/`）；MCP 补齐会话 JSON（含角色/权限）。登录、探针、文档和字节流不是工具。                                               |
| v0.5.2 | 2026-11-03 | 告警 Webhook 支持 Teams（Workflows Adaptive Card / Office MessageCard）；按 URL 识别                                                                       |
| v0.5.1 | 2026-10-29 | Webhook 保存与发送拒绝内网 / 本机 / 云元数据地址                                                                                                           |
| v0.5.0 | 2026-08-27 | 角色梯子；`{items}` 信封；embed MCP + OpenAPI；生产 Compose                                                                                                |
| v0.4.0 | 2026-08-26 | 后端对齐 STACK：chi + sqlx + `cmd/kkelk` 嵌 SPA；Compose 单服务                                                                                            |

## 开发进度记录

### 2026-12-11

- **FR-CHAN-01/02/03 统一渠道**：对齐 ELK Helper 的 channels 改造。后端 `models.Channel` + `service/channel` + `/api/v1/channels`；规则 `channel_ids` 落 `rule_channels`；`notifier.Dispatch` 推全部启用渠道；前端 `ChannelEditDialog`（类型下拉）+ 规则 `MultiSelect`。
  - **决策**：迁移行 SQL 一律写 `type='lark'`（URL 可能已加密，SQL 里看不到 host）；读取时 `channel.Decrypt` 与发送时 `IsTeamsWebhook` 再判 Teams。部分渠道失败只记 warn、告警仍 `sent`；全部失败才失败。绑了渠道就不再用 `lark_webhook`。API 不留 `/lark-configs` 别名（stable-api），只留 SPA 书签跳转。
  - **顺带修**：`ruleCols` 对 `lark_webhook`/`description` 加 COALESCE（旧库 NULL 扫进 string 会报错）；executor 删掉共享 `notifier` 字段（多 goroutine 改同一 client 的数据竞争）；日志不再打 webhook URL。
  - **验证**：`go build/vet/test ./...` 绿；集成测 `TestMigrateChannels` 三起点 + 重跑幂等（临时 `postgres:17-alpine`，已删）；`npx tsc --noEmit` 绿；`python3 dev.py route:contract kkelk` ok；Compose `up -d --build --force-recreate`，本机旧卷真实升级（2 渠道 / 3 绑定保留，`lark_configs` 已删），`/health` `/version` 200、无 token 401；浏览器：书签跳转、新建 Teams 渠道（id 续 3）、规则绑两渠道保存 → `[2,3]`、删被引用渠道被拒；测试数据已还原。
  - **遗留**：006 删表删列，上线前需人审。
- **kk-elk-helper 镜像仓**：独立仓 `kk-elk-helper` 改为 kkelk 的同步镜像：`scripts/sync_kkelk.py` 拷 kkelk + kkcore 快照（`third_party/kkcore/{go,web}`、`third_party/writeversion`），改写 `go.mod` replace / Vite·tsconfig 别名 / Dockerfile / Compose context；改写模式不匹配即失败。CI 合成单镜像 `image.yml`。
  - **决策**：kkelk 是唯一源，helper 不手改；Compose 的 Postgres 镜像可用 `POSTGRES_IMAGE` 覆盖（旧 ELK Helper 卷是 PG16，PG17 起不来，覆盖比 dump/restore 风险小，默认仍 17）。ES 服务名由 `elasticsearch` 改 `kkelk-elasticsearch`，旧数据源 URL 需在控制台改。
  - **顺带修**：scheduler 日志不再打 `*uint` 指针（`es_config_id`）；`.env.example` 补末尾换行（追加变量会粘到 `TZ=UTC`）。
  - **验证**：同步两次无差异；helper `go build/vet/test` 绿；helper Compose 带 `POSTGRES_IMAGE=postgres:16-alpine` 升级本机真实 ELK Helper 000004 卷（6 渠道 lark:2 teams:4、6 绑定，`lark_configs` 无），`/health` 200、无 token 401；浏览器登录 → `/channels` 6 行；`docker compose down`。升级前卷已备份 `~/backups/kk-elk-helper_postgres-data-20261211.tgz`。

### 2026-12-10

- **UX FR-UX-95（Alerts / 测结果关闭）**：告警详情：`leading` 复制日志 + 关闭；规则测结果关闭迁 `ModalFooter`。`npx tsc` ok。

### 2026-12-10

- **UX FR-UX-89（RuleEditDialog）**：规则编辑弹层脚改为 `ModalFooter` + `leading`（测试规则左置）；测试结果关闭仍 `ModalActions`。
  - **验证**：`npx tsc --noEmit` ok；`docker compose up -d --build --force-recreate` + `/health` 200；浏览器 `/rules`→新建规则：脚=`测试规则` 左 + `取消`/`保存` 右（`.modal-footer-leading`）。

### 2026-12-10

- **UX batch-82（SearchField）**：Alerts / Rules 工具栏 `Input type="search"` → `@kkcore/web` `SearchField`（`.search-field` + `aria-label`）；`index.css` 工具栏宽度改挂 `.toolbar .search-field`。
  - **验证**：`npx tsc --noEmit` 绿；Compose `:8096` healthy；浏览器 `/rules` `/alerts` 均见 `searchbox` + `.search-field`；`docker compose down`。

### 2026-12-10

- **UX batch-57（ModalFooter）**：Rules 导入 JSON / 克隆规则弹层 `ModalActions` → `ModalFooter` + `formId`（`kkelk-rule-import-form` / `kkelk-rule-clone-form`）。RuleEditDialog 保留 `ModalActions`（额外「测试」按钮）。
  - **验证**：`npx tsc --noEmit` 绿；Compose `:8096` healthy；浏览器 `/rules` → 导入 JSON → `.modal-footer` + `kkelk-rule-import-form`；`docker compose down`。

### 2026-12-09

- **UX batch-34**：多选/服务端列表迁 ListTable.selection / serverPagination（@kkcore/web 2.14.109）；见 kkcore 近窗。

### 2026-12-09

- **CleanupSettings last_execution DateTimeText（batch-21）**：清理上次执行时间改 `DateTimeText`。 验证：`npx tsc --noEmit` 绿；Compose healthy。

- **Users last_login DateTimeText（batch-20）**：用户列表 `last_login_at` 列改 `DateTimeText`。
  - **验证**：`npx tsc --noEmit` OK。

- **Rules ListTable（FR-CORE-WEB-42 batch-7）**：规则列表改 `ListTable`/`DateTimeText`/`formatApiError`。
  - **验证**：`npx tsc --noEmit` OK；Compose + 浏览器 `/rules` 表格与操作可见；`docker compose down`。

### 2026-12-09

- **Channels/Sources ListTable（FR-CORE-WEB-42 batch-5）**：渠道与数据源列表改 `ListTable`/`formatApiError`。
  - **验证**：`npx tsc --noEmit` OK；Compose + 浏览器 `/channels` `/sources` 表格与操作可见；`docker compose down`。

### 2026-12-09

- **Alerts 空态对齐 FR-CORE-WEB-42**：`SkeletonTable`/`EmptyState`/`DateTimeText`；保留服务端分页（不硬套客户端 `ListTable`）；`errMsg` 底层走 `formatApiError`。
  - **验证**：`cd frontend && npx tsc --noEmit` OK。

### 2026-12-04

- **chrome-align / SPA 命名**：`SsoConfig.tsx`→`Settings.tsx`（export `Settings`）；列表页 `ESConfigs`→`Sources`、`LarkConfigs`→`Channels`，与路由 `/settings` `/sources` `/channels` 对齐（`kk-spa-routes`）。API/表名仍为 `es-configs` / `lark_configs`。
- **决策**：只改前端页面文件与组件名，不碰后端 store/API（兼容）。
- **验证**：`cd kkelk/frontend && npx tsc --noEmit` 通过；`docker compose up -d --build --force-recreate`；`GET :8096/health` → `{"status":"ok"}`；无 token `GET /api/v1/auth/me` → 401 + `error_code` + `trace_id`；测完 `docker compose down`（未 `-v`）。
- **chrome-align**: deleted thin `frontend/src/feedback.tsx` / `theme.tsx` re-export barrels; callers import `FeedbackProvider` / `ThemeProvider` / `useFeedback` / `useTheme` directly from `@kkcore/web` (kk-core-align).
- **验证**: `npx tsc -b` OK; Compose sample rebuild + `/health` (see batch note under monorepo wave).

只记近窗（最新在上）。更早过程（决策、验证命令）在 [HISTORY.md](HISTORY.md)。权威行为以本文 FR 为准。

### 2026-11-09

- **规则同步和清理轮询改走 `pkg/schedule`**：同步间隔用 `Every`，立即触发仍走原来的 channel。清理配置每分钟用 `Loop` 看一次，钟点和开关仍读配置。
  - **取舍**：单条规则会在运行中改间隔（`ticker.Reset`），这条循环留着。
  - **验证**：`go test ./internal/worker/scheduler/ -count=1` 能编过。本机 Compose `GET /health` 为 `{"status":"ok"}`，`/version` 的 `built_at` 为 `2026-11-09T17:56:25Z`。测完 `docker compose down`（未加 `-v`）。镜像里 `USER kkelk` 挪到写 `/app/version.json` 之后，否则启动写版本文件权限不够。

### 2026-11-08

- **OpenAPI / MCP 对齐**：Swagger `servers` 为 `/`，路径是站点根上的完整路径（含 `/health`、`/ready`）。MCP 补会话 JSON，含角色和权限。登录、探针、文档页、字节流不是工具。 验证：`go test ./internal/mcp/ -count=1` 通过。

### 2026-11-03

- **控制台 RBAC（FR-RBAC-01/02/03）**：`005_roles_rbac.sql` + `EnsureRBAC`；`/api/v1/roles` `/permissions`；`/auth/me.permissions`；SPA `/roles` `/authorizations`；用户/设置按权限显隐。
- **决策**：与 kkexpire 同形；`003_roles.sql` 仅角色改名，RBAC 表另起 005。
- **验证**：`docker compose up -d --build --force-recreate`；`GET /health` 200；admin 登录后 `permissions=["*"]`，`GET /roles` 三系统角色，`GET /permissions` 目录非空。

### 2026-11-03

- **规则列表**：增加「上次执行」「状态」列（`last_run_time` + `run_count` 派生：未执行 / 正常 / 失败）。
- **规则演示数据**：`kkelk/scripts/seed_demo_rules.py` 写入 ES 索引 `demo-nginx-access-*`（13 条）、数据源 `demo-compose-es`、渠道 `demo-httpbin`、规则 3 条（5xx / slow / timeout）；`/rules/test` 命中 4/3/3。
- **修 createES 丢密码**：`models.ESConfig.Password` 为 `json:"-"`，POST 建源时密码被忽略致连通 401；`createES` 改为 map 解码接受 `password`（与 `updateES` 一致）。
- **验证**：`python3 kkelk/scripts/seed_demo_rules.py`；ES test success；规则 test success；调度后 `/alerts` 有命中（httpbin 非飞书/Teams 格式，推送 status 可能为 failed）。`npx tsc --noEmit`（frontend）。
- **SPA 路由对齐**（`kk-spa-routes`）：`/es-configs`→`/sources`、`/lark-configs`→`/channels`、`/sso-config`/`cleanup-config`→`/settings`；旧路径 `Navigate`。API 仍 `/es-configs` `/lark-configs`。
- **布局精简（Operate）**：侧栏改为短标签（规则/告警/数据源/渠道/用户/设置）；列表少列；OIDC 高级项折叠；清理表单三字段一行；规则/数据源/渠道弹窗去冗长 hint，模板与操作符说明压缩。
- **验证**：`cd kkelk/frontend && npx tsc --noEmit`；`docker compose build --no-cache && docker compose up -d --force-recreate`；`GET :8096/health`/`/ready`；浏览器确认侧栏与设置页文案。
- **导航**：清理任务并入系统设置页；`/cleanup-config` 重定向到 `/sso-config`；侧栏不再单独列清理。
- **OIDC UI**：系统设置改为单 OIDC 表单（同 kkfile/kknotify `OIDCSettingsFields`）；登录只一个 SSO 按钮；保存时删除多余提供方。
- **UI / OIDC**：系统设置对齐 `OIDCSettingsFields` + settings 卡片；登录 `oidcLogin`；渠道 EmptyState；UserMenu 多 IdP issuer。
- **Teams Webhook**：渠道/规则 Webhook URL 若为 Power Automate / Workflows（`logic.azure.com` 等）或 Office Incoming（`webhook.office.com`），发送与「测试连接」改用 Teams 载荷（Adaptive Card 信封或 MessageCard）；其它 URL 仍走飞书卡片。表名/API 仍为 `lark_configs`（兼容，无迁移）。
- **决策**：按 URL 自动识别，不新增 `channel_type` 字段，避免改表；与 kknotify Teams Workflows 载荷对齐。
- **验证**：`cd kkelk/backend && go test ./internal/worker/notifier/ ./internal/worker/executor/ ./internal/service/larkconfig/ ./internal/service/rule/ ./internal/api/`；`cd kkelk/frontend && npx tsc --noEmit`；`cd kkelk && docker compose up -d --build --force-recreate`；`GET /health` `/ready`；控制台渠道管理文案 + 登录特性点。
- **顺带修复**：`lark_configs.test_error` 新建时为 NULL，列表 `SELECT *` 扫进 `string` 失败；改为 COALESCE 列 + INSERT 写空串。
- **未做**：API Token；入站接收外部系统 POST 到 kkelk（本能力是出站推送到 Teams 让频道「接收」告警）。

### 2026-10-29

- **Webhook SSRF**：渠道和规则上的地址在保存前校验；告警发送和「测试连接」共用同一客户端，拨号时再核对解析出的 IP。拒绝本机、内网、链路本地、云元数据、带账号的 URL，以及解析到这些地址的主机名。不跟随重定向，不用环境变量代理。
- **决策**：保存时查 DNS，连接时再查一次，避免只在保存时查、之后被换成内网地址。飞书公网域名可以保存。已存的坏地址下次发送会被拒绝。
- **验证**：`cd kkelk/backend && go test ./internal/worker/notifier/ ./internal/worker/executor/ ./internal/service/larkconfig/ ./internal/service/rule/ ./internal/api/`（9 passed）。
- **未做**：API Token。
