# Workflow Server V2

当前提供数据库健康检查和任务创建接口。MySQL、Ollama 和 Codex 由 `internal/bootstrap/external.go` 初始化，`internal/bootstrap/app.go` 将它们注入到相应模块。`internal/bootstrap/config.go` 读取环境变量和默认值，`cmd/server/main.go` 启动装配后的 HTTP 服务。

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

[wf_ollama](../wf_ollama/README.md) 和 [wf_codex](../wf_codex/README.md) 是独立的 Go 服务模块，分别负责标题生成和创建会话。任务服务通过 OllamaService 和 CodexService 接口使用它们。服务端与两个模型服务共享 [wf_common](../wf_common/README.md) 中的 trace 包。四个仓库通过 go.mod 的 replace 在本地关联，需放在同一父目录下。

需要 Go 1.26 和一个可连接的 MySQL 数据库。本地 V2 使用独立数据库 `wf_new`。启动会检查连接。首次启动或模型变更时，确认 DSN 指向目标库后运行 `go run ./cmd/migrate`。该命令根据 `internal/dao/models.go` 执行 GORM AutoMigrate，可能修改已有表。服务启动时不自动迁移。

```sh
export WF_V2_MYSQL_DSN='user:password@tcp(127.0.0.1:3306)/wf_new?parseTime=true&charset=utf8mb4'
go run ./cmd/migrate
go run ./cmd/server
```

已有本地 `.env.local` 时，也可以执行 `source ./.env.local` 加载连接配置。该文件由 Git 忽略。

默认监听 `127.0.0.1:8788`，可用 `WF_V2_HTTP_ADDR` 覆盖。服务日志同时输出到终端和日志文件。每次启动时在 `logs/` 下按本地启动时间新建文件，例如 `202612291043.log`。同一分钟重复启动时依次加上 `-2`、`-3` 等后缀。进程运行期间持续写入该文件。设置 `WF_V2_LOG_FILE` 可指定目录和文件名前缀，例如 `/tmp/workflow/server.log` 会生成 `/tmp/workflow/server-202612291043.log`。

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
- 新任务以校验后的仓库目录为 `cwd` 调用 Codex `thread/start`，将返回的会话 ID 保存到 `workflow_tasks.thread_id`。任务以 `pending` 落库，提交事务后调用 `turn/start`。消息包含需求正文，若有实现思路则另起一段追加。此操作会启动 Codex 执行，沿用本机权限设置。
- Codex 确认接收后保存 `workflow_tasks.turn_id`，返回 HTTP 201，`data` 包含 `id`、`title`、`threadId`、`turnId` 和状态 `running`。服务收到同一会话和轮次的 `turn/completed` 后更新为 `completed`、`failed` 或 `interrupted`。提前到达的通知会等轮次 ID 落库后处理。进程退出或最终状态写入失败时，任务可能停留在 `running`。
- 消息发送失败或超时时保留任务并标为 `failed`，返回 HTTP 502 和 `codex_turn_start_failed`。状态回写失败返回 HTTP 503 和 `task_turn_update_failed`，任务可能停留在 `pending`。超时或写库失败时 Codex 可能已开始执行，请先核对会话。重复提交同一需求 ID 不会重发消息。
- 同一需求并发创建时通过需求行锁去重。已有任务直接返回，迁移前没有会话的历史任务返回空 `threadId`。
- 先运行 `go run ./cmd/migrate` 添加字段。V2 在监听 HTTP 前启动并初始化本机 `codex app-server --stdio`，可通过 `WF_V2_CODEX_BIN` 指定可执行文件路径。初始化失败会终止服务启动，数据库迁移命令无需 Codex。会话创建串行执行，含排队超时 30 秒。失败返回 HTTP 502 和 `codex_thread_start_failed`，不插入新任务。
- 目前未实现进程重启后的会话恢复。首次发送消息前的空会话可能仅存在于 App Server 内存。若创建会话后数据库写入失败，数据库事务无法撤销外部会话。

```sh
curl -i http://127.0.0.1:8788/api/tasks \
  --json '{"repositoryPath":"/absolute/path/to/workspace","requirement":"支持任务创建"}'
```

会话内容由 Codex 管理。通过任务保存的 `threadId` 调用 `wf_codex.Service.ReadThread` 读取会话和轮次内容，工作台数据库仅保存任务执行状态和关联 ID。

## 通过 SSE 获取回复

创建任务后，用返回的 `threadId` 和 `turnId` 连接 `GET /api/threads/reply?threadId=...&turnId=...`。服务通过 Codex 增量事件发送 `reply_delta`，每条事件的 JSON 数据包含 `threadId`、`turnId`、`text` 和 `status`。轮次结束时发送一条包含完整正文的 `reply` 事件并关闭连接。等待期间发送 SSE 注释保活，连续读取失败时发送 `reply_error`。单次连接最长等待 10 分钟。

浏览器可用 `EventSource` 监听 `reply_delta`、`reply` 和 `reply_error`。收到 `reply` 后调用 `close()`。再次连接时仍按相同轮次从 Codex 读取正文。
