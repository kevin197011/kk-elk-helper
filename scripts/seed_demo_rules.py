#!/usr/bin/env python3
# Copyright (c) 2026 kk
#
# This software is released under the MIT License.
# https://opensource.org/licenses/MIT

"""Seed local Compose ES + kkelk API with demo rules for manual UI testing.

Usage (repo or kkelk cwd):
  python3 kkelk/scripts/seed_demo_rules.py
  KKELK_URL=http://127.0.0.1:8096 ES_URL=https://127.0.0.1:9200 \\
    ES_USER=elastic ES_PASS=changeme python3 kkelk/scripts/seed_demo_rules.py
"""

from __future__ import annotations

import json
import os
import ssl
import sys
import urllib.error
import urllib.request
from datetime import datetime, timedelta, timezone
from typing import Any

KKELK = os.environ.get("KKELK_URL", "http://127.0.0.1:8096").rstrip("/")
ES = os.environ.get("ES_URL", "https://127.0.0.1:9200").rstrip("/")
ES_USER = os.environ.get("ES_USER", "elastic")
ES_PASS = os.environ.get("ES_PASS", "changeme")
ADMIN_USER = os.environ.get("ADMIN_USERNAME", "admin")
ADMIN_PASS = os.environ.get("ADMIN_PASSWORD", "admin123")

# Docker-network URL stored in kkelk (backend talks to ES from the app container).
ES_IN_DOCKER = os.environ.get("ES_IN_DOCKER", "https://kkelk-elasticsearch:9200")

INDEX = f"demo-nginx-access-{datetime.now(timezone.utc).strftime('%Y.%m.%d')}"
INDEX_PATTERN = "demo-nginx-access-*"
CTX = ssl._create_unverified_context()


def http_json(
    url: str,
    *,
    method: str = "GET",
    body: Any | None = None,
    headers: dict[str, str] | None = None,
    auth: tuple[str, str] | None = None,
) -> Any:
    data = None
    hdrs = dict(headers or {})
    if body is not None:
        data = json.dumps(body).encode()
        hdrs.setdefault("Content-Type", "application/json")
    req = urllib.request.Request(url, data=data, headers=hdrs, method=method)
    if auth:
        import base64

        token = base64.b64encode(f"{auth[0]}:{auth[1]}".encode()).decode()
        req.add_header("Authorization", f"Basic {token}")
    try:
        with urllib.request.urlopen(req, context=CTX, timeout=30) as resp:
            raw = resp.read().decode()
            return json.loads(raw) if raw else None
    except urllib.error.HTTPError as e:
        err = e.read().decode()
        raise SystemExit(f"{method} {url} -> {e.code}: {err}") from e


def es(path: str, *, method: str = "GET", body: Any | None = None) -> Any:
    return http_json(f"{ES}{path}", method=method, body=body, auth=(ES_USER, ES_PASS))


def api(token: str, path: str, *, method: str = "GET", body: Any | None = None) -> Any:
    return http_json(
        f"{KKELK}/api/v1{path}",
        method=method,
        body=body,
        headers={"Authorization": f"Bearer {token}"},
    )


def seed_es_logs() -> int:
    now = datetime.now(timezone.utc)
    docs: list[dict[str, Any]] = []
    # Hits for 5xx / >=400 rules
    for i, code in enumerate([500, 502, 503, 404, 499]):
        docs.append(
            {
                "@timestamp": (now - timedelta(seconds=30 + i))
                .isoformat()
                .replace("+00:00", "Z"),
                "response_code": code,
                "responsetime": 0.4 + i * 0.1,
                "request": f"GET /api/v1/orders/{1000 + i} HTTP/1.1",
                "domain": "api.demo.local",
                "cf_ray": f"demo-ray-{i}",
                "message": f"upstream error status={code}",
            }
        )
    # Slow OK requests
    for i in range(3):
        docs.append(
            {
                "@timestamp": (now - timedelta(seconds=10 + i))
                .isoformat()
                .replace("+00:00", "Z"),
                "response_code": 200,
                "responsetime": 4.5 + i,
                "request": f"GET /api/v1/report?page={i} HTTP/1.1",
                "domain": "api.demo.local",
                "message": "request completed with timeout warning",
            }
        )
    # Noise OK fast
    for i in range(5):
        docs.append(
            {
                "@timestamp": (now - timedelta(seconds=5 + i))
                .isoformat()
                .replace("+00:00", "Z"),
                "response_code": 200,
                "responsetime": 0.05,
                "request": f"GET /health HTTP/1.1",
                "domain": "api.demo.local",
                "message": "ok",
            }
        )

    # Recreate index for idempotent demo
    try:
        es(f"/{INDEX}", method="DELETE")
    except SystemExit as e:
        if "404" not in str(e):
            raise
    es(
        f"/{INDEX}",
        method="PUT",
        body={
            "mappings": {
                "properties": {
                    "@timestamp": {"type": "date"},
                    "response_code": {"type": "integer"},
                    "responsetime": {"type": "float"},
                    "request": {
                        "type": "text",
                        "fields": {"keyword": {"type": "keyword"}},
                    },
                    "domain": {"type": "keyword"},
                    "cf_ray": {"type": "keyword"},
                    "message": {"type": "text"},
                }
            }
        },
    )
    bulk_lines: list[str] = []
    for d in docs:
        bulk_lines.append(json.dumps({"index": {"_index": INDEX}}))
        bulk_lines.append(json.dumps(d))
    bulk_body = ("\n".join(bulk_lines) + "\n").encode()
    req = urllib.request.Request(
        f"{ES}/_bulk",
        data=bulk_body,
        headers={"Content-Type": "application/x-ndjson"},
        method="POST",
    )
    import base64

    req.add_header(
        "Authorization",
        "Basic " + base64.b64encode(f"{ES_USER}:{ES_PASS}".encode()).decode(),
    )
    with urllib.request.urlopen(req, context=CTX, timeout=30) as resp:
        result = json.loads(resp.read().decode())
    if result.get("errors"):
        raise SystemExit(f"bulk errors: {result}")
    es("/_refresh", method="POST")
    print(f"[es] indexed {len(docs)} docs -> {INDEX}")
    return len(docs)


def ensure_es_config(token: str) -> int:
    payload = {
        "name": "demo-compose-es",
        "url": ES_IN_DOCKER,
        "username": ES_USER,
        "password": ES_PASS,
        "use_ssl": True,
        "skip_verify": True,
        "is_default": True,
        "enabled": True,
        "description": "Compose Elasticsearch (demo seed)",
    }
    items = api(token, "/es-configs").get("items") or []
    for c in items:
        if c.get("name") == "demo-compose-es":
            cid = int(c["id"])
            # Always refresh password (create historically dropped json:"-" password).
            api(token, f"/es-configs/{cid}", method="PUT", body=payload)
            print(f"[api] ES config updated id={cid}")
            test = api(token, f"/es-configs/{cid}/test", method="POST")
            print(f"[api] ES test -> {test}")
            return cid
    created = api(token, "/es-configs", method="POST", body=payload)
    cid = int((created.get("data") or created).get("id"))
    print(f"[api] ES config created id={cid}")
    test = api(token, f"/es-configs/{cid}/test", method="POST")
    print(f"[api] ES test -> {test}")
    return cid


def ensure_channel(token: str) -> int:
    """Public httpbin sink so send path can succeed without Teams/Lark secrets."""
    name = "demo-httpbin"
    url = "https://httpbin.org/post"
    items = api(token, "/lark-configs").get("items") or []
    for c in items:
        if c.get("name") == name:
            print(f"[api] channel exists id={c['id']}")
            return int(c["id"])
    created = api(
        token,
        "/lark-configs",
        method="POST",
        body={
            "name": name,
            "webhook_url": url,
            "is_default": True,
            "enabled": True,
            "description": "Demo sink (httpbin); not Lark/Teams card format",
        },
    )
    cid = int((created.get("data") or created).get("id"))
    print(f"[api] channel created id={cid}")
    return cid


def upsert_rule(token: str, body: dict[str, Any]) -> int:
    items = api(token, "/rules").get("items") or []
    for r in items:
        if r.get("name") == body["name"]:
            rid = int(r["id"])
            api(token, f"/rules/{rid}", method="PUT", body=body)
            print(f"[api] rule updated id={rid} name={body['name']}")
            return rid
    created = api(token, "/rules", method="POST", body=body)
    rule = created.get("data") or created
    rid = int(rule["id"])
    print(f"[api] rule created id={rid} name={body['name']}")
    return rid


def test_rule(token: str, body: dict[str, Any]) -> None:
    res = api(token, "/rules/test", method="POST", body=body)
    ok = res.get("success")
    count = (res.get("data") or {}).get("count")
    err = res.get("error")
    print(f"[test] {body['name']}: success={ok} count={count} error={err}")


def main() -> int:
    print(f"KKELK={KKELK} ES={ES} index={INDEX}")
    login = http_json(
        f"{KKELK}/api/v1/auth/local/login",
        method="POST",
        body={"username": ADMIN_USER, "password": ADMIN_PASS},
    )
    token = login.get("token") or (login.get("data") or {}).get("token")
    if not token:
        raise SystemExit(f"login failed: {login}")

    seed_es_logs()
    es_id = ensure_es_config(token)
    ch_id = ensure_channel(token)

    rules = [
        {
            "name": "demo-nginx-5xx",
            "index_pattern": INDEX_PATTERN,
            "description": "Demo: 5xx / client abort sample",
            "enabled": True,
            "interval": 60,
            "es_config_id": es_id,
            "lark_config_id": ch_id,
            "lark_webhook": "",
            "queries": [
                {
                    "field": "response_code",
                    "operator": ">=",
                    "value": 500,
                    "logic": "or",
                },
                {
                    "field": "response_code",
                    "operator": "=",
                    "value": 499,
                    "logic": "or",
                },
            ],
        },
        {
            "name": "demo-nginx-slow",
            "index_pattern": INDEX_PATTERN,
            "description": "Demo: slow 200s (responsetime > 3)",
            "enabled": True,
            "interval": 60,
            "es_config_id": es_id,
            "lark_config_id": ch_id,
            "lark_webhook": "",
            "queries": [
                {"field": "responsetime", "operator": ">", "value": 3, "logic": "and"},
                {
                    "field": "response_code",
                    "operator": "=",
                    "value": 200,
                    "logic": "and",
                },
            ],
        },
        {
            "name": "demo-nginx-timeout-msg",
            "index_pattern": INDEX_PATTERN,
            "description": "Demo: message contains timeout (disabled by default)",
            "enabled": False,
            "interval": 120,
            "es_config_id": es_id,
            "lark_config_id": ch_id,
            "lark_webhook": "",
            "queries": [
                {"field": "message", "operator": "contains", "value": "timeout"}
            ],
        },
    ]

    for body in rules:
        upsert_rule(token, body)
        test_rule(token, body)

    # create/update triggers scheduler; wait briefly for first hits.
    import time

    time.sleep(8)
    alerts = api(token, "/alerts?page=1&page_size=10")
    items = alerts.get("items") or []
    print(f"[api] alerts total≈{alerts.get('total')} recent={len(items)}")
    for a in items[:5]:
        name = (a.get("rule") or {}).get("name") or a.get("rule_id")
        print(
            f"  - id={a.get('id')} rule={name} count={a.get('log_count')} status={a.get('status')}"
        )
    print(
        "Done. Open /rules (test query) and /alerts.\n"
        "Note: demo-httpbin is not Lark/Teams — push status may be failed while query/hit still works."
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
