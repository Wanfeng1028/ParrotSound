# ParrotSound Go Backend

鹦音坊 Go 后端，按设计文档 v1.0–v1.2 落地为 **Hertz 网关 + Kitex 微服务**。HTTP 路径、请求参数和 `{code,msg,data}` 响应与现有 Vue 前端、Node 版接口保持一致。

## 架构

```
Vue 前端
   │ HTTP
   ▼
Hertz 网关 (:3000)
   │ Kitex RPC（etcd 发现或直连）
   ├── user-service    (:8890)  认证 / 用户 / 通知 / 互动
   ├── voice-service   (:8889)  音色库 / 克隆 / 社区计数
   └── dubbing-service (:8888)  配音选项 / 异步任务 / 记录
         │
         ├── PostgreSQL  业务数据、任务表、outbox
         ├── Redis       缓存、验证码、Asynq
         └── Jaeger      OpenTelemetry 链路
```

- 网关负责 JWT、限流、CORS、Gzip、慢请求日志、文件上传和协议转换。
- 配音 / 教学 / AI 文稿走 Asynq 异步任务，前端轮询 `GET /api/tasks/:taskId`。
- 跨服务副作用使用 Transactional Outbox + 幂等消费者。
- `AI_API_KEY` 为空时使用本地 mock 文案；`SMTP_HOST` 为空时验证码进入开发模式并在响应中返回 `code`。

阶段 2 的 Kitex 拆分主要用于完整微服务链路（IDL、发现、RPC、追踪、熔断），当前规模下单体加 Worker 也足够；本仓库按阶段 3 目标交付可运行实现。

## 本地启动

依赖：Go 1.22+（`go.mod` 使用 toolchain 自动获取所需版本）、PostgreSQL 15+、Redis 7+。etcd / Jaeger 可选。

```bash
cd parrot-backend-go
cp .env.example .env
# 确保 PostgreSQL 已创建用户 parrot / 数据库 parrot
./scripts/start-local.sh
```

未配置 `ETCD_ADDR` 时，网关通过 `*_SERVICE_ADDR` 直连三个微服务。

默认地址：

- 网关：http://localhost:3000
- 演示用户：`demo@parrot.local`，密码来自 `DEMO_PASSWORD`（留空则看启动日志）
- 管理员：`admin`，密码来自 `ADMIN_PASSWORD`（留空则看启动日志）

## Docker Compose

Docker 环境当前仓库的 Compose 文件已覆盖网关、三个微服务、PostgreSQL、Redis、etcd、Jaeger。宿主机未安装 Docker 时请使用上面的本地启动方式。

```bash
cd parrot-backend-go
cp .env.example .env
docker compose up -d --build
```

Compose 会覆盖容器内的 `PG_HOST`、`REDIS_URL`、`ETCD_ADDR`，即使 `.env` 仍写着 localhost 也能互通。

## 常用命令

```bash
go build ./...
go vet ./...
go test ./...
make docker-up
make docker-down
```

## 主要接口

统一成功响应：`{ "code": 200, "msg": "ok", "data": ... }`

分页：`data: { items, total, page, pageSize }`

任务创建：`data: { taskId, status: "queued" }`

任务查询：`data: { taskId, status, progress, result, error }`

| 模块 | 路径 |
| --- | --- |
| 认证 | `/api/auth/send-code` `register` `login` `social-login` `reset-password` `me` |
| 配音 | `/api/dubbing/options` `ai-generate` `preview` `export` `records` |
| 声音 | `/api/voices/library` `my` `POST /api/voices` `describe-ai` |
| 教学 | `/api/teaching/projects` `ai-script` `generate` |
| 社区 | `/api/community/voices` `rankings` `like` `play` `favorite` `use` |
| 用户 | `/api/users/profile` `password` `history` `interactions` `notifications` |
| 帮助 | `/api/help/tutorials` `feedback` |
| 任务 | `/api/tasks/:taskId` |
| 管理 | `/api/admin/login` `stats` `users` `voices` `jobs` `feedbacks` `teaching` |

## 环境变量

见 `.env.example`。关键项：

| 变量 | 说明 |
| --- | --- |
| `JWT_SECRET` | JWT 密钥 |
| `REDIS_URL` | Redis URL 或 `host:port` |
| `PG_*` | PostgreSQL 连接 |
| `AI_API_KEY` | 为空则 mock |
| `SMTP_HOST` | 为空则验证码开发模式 |
| `ETCD_ADDR` | 为空则直连微服务 |
| `JAEGER_ENDPOINT` | OTLP HTTP，默认 `localhost:4318` |
