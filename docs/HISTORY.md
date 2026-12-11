# KKELK — 需求历史归档

> 从 `REQUIREMENTS.md` 近窗截出，**不改产品行为**。
> Agent：**修旧行为 / 查版本原因 / 复现历史验收** 时再读本文。日常实现只读 `REQUIREMENTS.md` 的 FR/NFR。
> 权威仍是现行 FR；本文只保留当时的变更说明、决策与验证命令。

## 开发进度记录（近窗之前）

### 2026-08-18

- **kkcore v2.9.5 接入**：改密守卫改 `pkg/localauth`。进度曾写 DefaultLadder——**代码仍是 admin/user**，以 §2 为准。
- **改密对齐**：`POST /auth/change-password`；SSO 400；`/auth/me` 带 `auth_type`。旧 `PUT /auth/password` 仍可用。

### 2026-08-18

- **认证收口**：scopes 无 `offline_access`、登出只清本站。契约见 [OIDC-RP.md](../../docs/OIDC-RP.md)。

### 2026-08-14

- **OIDC client secret at rest**：`sso_providers.config_json.client_secret` 用 `security.MaybeEncrypt`/`MaybeDecrypt`。
- **多 IdP**：`oidcrp.Client` + `TokenRedirect`；路径 `/api/v1/auth/sso/oidc/:id/{login,callback}`。
- **验证**：`go test ./internal/service/sso/ ./internal/service/auth/ ./internal/api/handlers/`。

### 2026-08-05

- **Modal CRUD**：规则新建/编辑仅走 `RulesPage` + `RuleEditDialog`。
- **验证**：`cd kkelk/frontend && npm run build`。

---

## 开发进度记录（近窗之前）

### 2026-10-21

- **SSO 角色锁定**：管理员把 OIDC 用户改成另一个角色后写 `users.role_manual`，之后登录走 `oidcrp.StoredRole`，不再被 Claim 盖掉。没改过的仍跟 IdP。判定在 kkcore，列留在本产品。

只记近窗（最新在上）。更早过程（决策、验证命令）在 [HISTORY.md](HISTORY.md)。权威行为以本文 FR 为准。

### 2026-09-05

- **鉴权信封（FR-CORE-GO-15）**：JWT 门 `authMW` 成功后 `httpserver.WithActor`；失败 `WriteAuthError`（`writeErr` 仍给业务）。users/SSO 组与 cleanup 写接口改 `RequireRole("admin")`。GET cleanup / 规则概览不锁 admin。
  - **验证**：`cd kkelk/backend && go test ./internal/api/` 编译通过（包内无测试）。

### 2026-08-30

- **登录 chrome（FR-CORE-WEB-29）**：用户名改 `@kkcore/web` `Input`。
  - **验证**：本目录 `docker compose up -d --build --force-recreate`。

### 2026-08-27

- **侧栏命名**：对齐 kknotify/kkfile：概览、规则管理、告警历史、数据源管理、渠道管理、用户管理、系统设置（含 OIDC + 清理）。页头同名。
- **验证（侧栏）**：`cd kkelk && docker compose up -d --build --force-recreate`；浏览器登录后侧栏八项与页头一致。
- **收口缺口**：角色 `admin`/`operator`/`viewer`（`003_roles.sql` 把旧 `user` 改 `viewer`）；SSO `DefaultLadder` + `IdentityAliases`。列表 `{items}` / `WriteList`，单资源裸对象，错误 `WriteError`。嵌入 OpenAPI + Swagger `/api/docs`。embed MCP：`GET /mcp`、`kkelk mcp`。删旧 `env.example`；加 `docker-compose.prod.yml`。
- **决策**：viewer 只读；operator 可写规则/数据源/渠道/告警；用户与 SSO、清理仍 admin。kkelk 无 Token 表，Cursor MCP 用登录 JWT。
- **验证**：`cd kkelk/backend && go test ./...`（6 passed）；`cd kkelk/frontend && npx tsc --noEmit`；`cd kkelk && docker compose up -d --build --force-recreate`；`GET /health` `/ready` 200；登录后 `/auth/me` 裸对象 `role=admin`，`/users` `{items}`；浏览器：登录、规则 Modal「新建规则」、用户角色 只读/操作员/管理员、`/api/docs` Swagger。

### 2026-08-26

- **栈对齐**：`kkelk` 按 `docs/STACK.md` 改成单二进制。模块 `github.com/kevin197011/kkelk`；入口 `backend/cmd/kkelk` embed SPA；HTTP chi v5；DB sqlx + 嵌入 SQL（旧 golang-migrate 表改名，已有库不重跑 `001`）；去掉 Gin/GORM/独立前端容器。角色仍 `admin`/`user`。
- **决策**：保留 `{data}` 信封与 `/auth/login`；多 IdP 路径不动；Postgres 卷沿用 `elk_helper`/`postgres` 以免清数据。
- **验证**：`cd kkelk/backend && go test ./...`（6 passed）；`cd kkelk && docker compose up -d --build --force-recreate`；`GET /health` `/ready` 200；浏览器登录 admin、仪表盘/规则/用户页、UserMenu「修改密码」。
- **前端重写**：`kkelk/frontend` 对齐 kknotify / `docs/STACK.md`。React 19.2 + react-router-dom 7 + Vite 8 + TypeScript 5.9 + `@kkcore/web`。去掉 antd / react-query / recharts / axios / dayjs。
- **决策**：API 走默认 `api()` + `kk_session_token`（`migrateLegacyTokenKeys` 兼容旧 `token`）；信封 `{ data: T }` 在页面 unwrap。登录仍 `POST /auth/login`；SSO 用 `GET /auth/sso/providers` → `/api/v1/auth/sso/oidc/:id/login`。UserMenu 必须 `userMenuAuth(api)`。仪表盘用 `StatCard` + `TrendChart` 替代 recharts。
- **验证（前端）**：`cd kkelk/frontend && npx tsc --noEmit`。
- **未做**：角色梯子仍是 admin/user；无 embed MCP。

### 2026-08-23

- **需求补全 + 端口**：`REQUIREMENTS.md` 按代码写成 As-Is。`docs/STACK.md` 与根 `README.md` 登记 kkelk **8096**。Compose 宿主机映射 `KKELK_PORT`→容器 8080，避免默认 8080 撞 kksso。
- **未做**：角色梯子 `admin`/`operator`/`viewer`；embed MCP；README 仍偏长。
- **验证**：文档 + compose 端口字段；`docker compose config`（在 `kkelk/`）。

---

## 变更记录（近窗之前）

| 版本   | 日期       | 说明                                                                                |
| ------ | ---------- | ----------------------------------------------------------------------------------- |
| v0.3.0 | 2026-08-26 | 前端对齐 kknotify / STACK.md：React 19、RR7、Vite 8、`@kkcore/web`，去掉 Ant Design |
| v0.2.0 | 2026-08-23 | 补齐需求正文（As-Is）；宿主机端口登记 **8096**                                      |
| v0.1.x | 2026-08    | OIDC / 改密 / Modal CRUD（见进度）                                                  |
