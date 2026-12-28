# Workflow Server V2

当前提供 Go 服务骨架和数据库健康检查。MySQL 和 Ollama 由 `internal/bootstrap/external.go` 初始化，`internal/bootstrap/app.go` 将它们注入到相应模块。`internal/bootstrap/config.go` 读取环境变量和默认值，`cmd/server/main.go` 启动装配后的 HTTP 服务。

| 包 | 职责 |
| --- | --- |
| `bootstrap` | 初始化共享资源并装配各模块 |
| `router` | 注册 Gin 路由 |
| `response` | 统一 JSON 响应格式 |
| `controller` | 处理 HTTP 请求和响应 |
| `service` | 执行业务逻辑 |
| `repo` | 为业务层提供数据访问入口 |
| `dao` | 通过 GORM 连接和操作 MySQL |
| `cache` | 预留缓存实现的位置 |

## 本地启动

Ollama HTTP 客户端来自独立 Go 模块 [wf_ollama](../wf_ollama/README.md)。本地通过 `go.mod` 中的 `replace` 引用，两个仓库需放在同一父目录下。

需要 Go 1.26 和一个可连接的 MySQL 数据库。本地 V2 使用独立数据库 `wf_new`。启动会检查连接。首次启动或模型变更时，确认 DSN 指向目标库后运行 `go run ./cmd/migrate`。该命令根据 `internal/dao/models.go` 执行 GORM AutoMigrate，可能修改已有表。服务启动时不自动迁移。

```sh
export WF_V2_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/wf_new?parseTime=true&charset=utf8mb4'
go run ./cmd/migrate
go run ./cmd/server
```

已有本地 `.env.local` 时，也可以执行 `source ./.env.local` 加载连接配置。该文件由 Git 忽略。

默认监听 `127.0.0.1:8788`，可用 `WF_V2_HTTP_ADDR` 覆盖。

```sh
curl -i http://127.0.0.1:8788/api/health
```

运行中的服务在数据库可用时返回 HTTP 200，连接检查失败时返回 HTTP 503。

## JSON 响应约定

每次 HTTP 请求由 V2 生成 `trace_id`，通过 Go context 传递，并在响应头 `X-Trace-ID` 返回。调用 Ollama 时沿用同一个 ID。V2 的 HTTP 响应日志记录整次请求的总耗时，Ollama 响应日志记录模型调用的耗时。

HTTP 状态码表示请求结果。响应体始终包含 `code`、`data`、`msg`、`detail` 四个字段。

- 成功时 `code` 固定为字符串 `"200"`，包括 HTTP 201。结果放在 `data` 中。
- 失败时 `code` 使用稳定的错误标识，`msg` 用于展示，`data` 为 `{}`。
- `detail` 当前为空字符串，服务端内部错误记录在日志中。

```json
{"code":"200","data":{"status":"ok"},"msg":"","detail":""}
```

```json
{"code":"validation_error","data":{},"msg":"requirement 不能为空","detail":""}
```

## 创建任务

`POST /api/tasks` 接收 JSON。必填 `repositoryPath` 和 `requirement`，可选 `implementationApproach` 和 `requirementId`。

选择一个绝对目录。服务会用本机 Git 检查该目录本身或其子目录内是否至少有一个有效的 Git 工作树，找到后即通过校验。

- 手动创建使用本地 Ollama 生成约 10 字的标题。模型和标题提示词由 `wf_ollama` 管理。Ollama 无法生成有效标题时，从需求正文提取。
- 从需求转开发时，用 `requirementId` 查询 V2 数据库的 `workflow_requirements`，直接沿用需求标题。找不到需求时返回 HTTP 404。已有开发任务时返回 HTTP 200 和原任务。本批提供需求标题表，暂未实现需求录入接口。
- 创建成功返回 HTTP 201，`data` 包含 `id`、`title` 和初始状态 `pending`。创建接口完成落库后返回。

```sh
curl -i http://127.0.0.1:8788/api/tasks \
  --json '{"repositoryPath":"/absolute/path/to/workspace","requirement":"支持任务创建"}'
```
