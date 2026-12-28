# 调用链追踪

本工作区所有新增和修改的业务链路都必须沿用同一套 trace_id 约定。以下规则也适用于新增模块。

- 统一使用 wf_common/trace。V2 HTTP 路由接入 traceRequest，由服务端建立调用链并通过 X-Trace-ID 响应头返回 ID。独立任务或独立调用入口使用 trace.Ensure(ctx)，继续传递其返回的 context。
- 从请求或任务入口到控制器、服务、数据访问和下游客户端，逐层传递同一个 context 或其派生 context。重试、降级和异步分支沿用原 ID，禁止在链路中用 context.Background() 或 context.TODO() 替换上下文。
- 请求和任务相关日志（包括错误和降级日志）统一记录 trace_id，使用 trace.ID(ctx) 取值。下游 HTTP 请求通过 trace.Header 设置同一 ID。HTTP 入口和下游调用的完成日志记录状态或错误及耗时。
- 新增或修改调用链时，测试覆盖相关边界，验证入口 ID 非空、响应头、日志与下游收到的 ID 一致。独立入口验证无 ID 时生成、有 ID 时复用。

# 接口 DTO

- 今后新增或修改接口 DTO 时，请求类型统一以 Request 结尾，响应类型统一以 Response 结尾，不再使用 Input、Output 或 DTO 后缀。
- 请求 DTO 直接定义在所属包内，包内直接使用类型名，其他包通过包名引用。wf_server_v2 的 HTTP 请求 DTO 定义在对应的 controller 文件中（例如 controller/task.go 中的 CreateTaskRequest），由 controller 绑定后转换为业务参数传给 service。wf_server_v2 的响应 DTO 仍放在 internal/response。
- 固定结构的接口数据使用具名 DTO，避免用匿名结构体或 gin.H 代替。领域模型与数据库记录保持各自的命名。

# MySQL

使用 GORM 模型管理 MySQL 表结构、索引和数据读写。模型定义在 internal/dao，迁移通过 go run ./cmd/migrate 显式执行。

写入方法按业务行为命名。新增使用 `Create`，修改已有记录使用 `Update`，不存在时创建、已存在时修改使用 `Upsert`。避免使用 `Insert`。重复请求仅返回原记录且不修改数据时，保留 `Create` 语义。
