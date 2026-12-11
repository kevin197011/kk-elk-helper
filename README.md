# KKELK

> 由 kk-aiops `kkelk` 同步生成（d3478224，含未提交改动）。改代码请回 kk-aiops，再运行 `python3 scripts/sync_kkelk.py`。

ES 日志规则告警控制台：登记 Elasticsearch 数据源，按规则周期查询，命中后推飞书/Lark Webhook 并落历史。

详细需求与 API 见 [docs/REQUIREMENTS.md](docs/REQUIREMENTS.md)。

## 功能

- 多 ES 数据源（TLS / skip verify / 连通测试）
- 规则 CRUD、试跑、导入导出
- Worker 间隔调度 + Webhook 推送 + 告警历史
- 本地登录 + 多 IdP OIDC；本地账号改密

## 技术栈

单 Go 二进制嵌入 React SPA。chi v5 + sqlx + Postgres 17；前端 React 19 / RR7 / Vite 8 / `@kkcore/web`。

## 快速开始

```bash
cp .env.example .env   # 生产务必改 SESSION_SECRET / ADMIN_PASSWORD
docker compose up -d --build --force-recreate
# 或 rake run
```

- 控制台：http://localhost:8096（`KKELK_PORT`）
- 健康：`GET /health`、`GET /ready`
- 默认账号：`admin` / `admin123`（仅开发）

Compose 同时拉起 Postgres 与 Elasticsearch 8（证书在 `certs/`）。已有 `postgres-data` 卷沿用库名 `elk_helper`，不要用 `down -v` 验收。

## 本地前端

```bash
cd frontend
npm install
npm run dev   # 代理 /api → http://localhost:8096
```

## 许可证

MIT
