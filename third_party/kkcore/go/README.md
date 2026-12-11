# kkcore/go — 后端核心库

模块：`github.com/kevin/kk-aiops/kkcore/go`

| 包                | 用途                                                                          |
| ----------------- | ----------------------------------------------------------------------------- |
| `pkg/apiresponse` | 统一 REST 错误/列表（`field_errors`）                                         |
| `pkg/log`         | `LOG_LEVEL` / `LOG_FORMAT`、access log                                        |
| `pkg/sessionjwt`  | 会话 JWT                                                                      |
| `pkg/apipath`     | `/api/v1` 前缀                                                                |
| `pkg/config`      | 共享配置加载                                                                  |
| `pkg/client`      | 产品间 HTTP 客户端                                                            |
| `pkg/catalog`     | 服务目录                                                                      |
| `pkg/register`    | 服务注册                                                                      |
| `pkg/crypto`      | AES-GCM、bcrypt、HashToken、DeriveKey、Random*、Blob、Fingerprint、MaskSecret |
| `pkg/bridge` …    | MCP 嵌入（见 [docs/MCP.md](../../docs/MCP.md)）                               |

```bash
go test ./...
```

产品 `go.mod`：

```go
require github.com/kevin/kk-aiops/kkcore/go v0.0.0
replace github.com/kevin/kk-aiops/kkcore/go => ../../kkcore/go
```

Docker：`COPY kkcore/go /kkcore/go`
