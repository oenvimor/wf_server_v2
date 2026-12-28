# Workflow Server V2

当前提供 Go 服务骨架和数据库健康检查。依赖由 `cmd/server/main.go` 统一装配。

| 包 | 职责 |
| --- | --- |
| `router` | 注册 Gin 路由 |
| `controller` | 处理 HTTP 请求和响应 |
| `service` | 执行业务逻辑 |
| `repo` | 为业务层提供数据访问入口 |
| `dao` | 通过 GORM 连接和操作 MySQL |
| `cache` | 预留缓存实现的位置 |

## 本地启动

需要 Go 1.26 和一个可连接的 MySQL 数据库。请使用新服务的独立数据库。启动会检查连接，暂时没有建表或迁移逻辑。

```sh
export WF_V2_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/workflow_v2?parseTime=true&charset=utf8mb4'
go run ./cmd/server
```

默认监听 `127.0.0.1:8788`，可用 `WF_V2_HTTP_ADDR` 覆盖。

```sh
curl -i http://127.0.0.1:8788/api/health
```

运行中的服务在数据库可用时返回 HTTP 200，连接检查失败时返回 HTTP 503。
