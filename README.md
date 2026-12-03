# Laravel Go Full-Stack Demo

基于官方 **[Laravel Go](https://laravel.com/go)**（`go.laravel.com v0.1.0` + Go `1.27` + React 19 + Inertia `3.11` + Reverb + Node 22 SSR + SQLite）搭建的全栈能力演示项目，集中展示了 Laravel Go 的核心特性、架构组织方式以及真实容器压测表现。

## 演示页面与覆盖特性

| 页面 | 路由 | 展示的 Laravel Go 能力 |
| --- | --- | --- |
| **任务清单** | `/` | ORM 关联预加载（`has_many` + `With("comments")`）、`search.Query` 全文检索、`Paginate(6)`、`cache.Remember`、**Inertia Deferred Props**、**Reverb Live Props**（多标签页实时同步）、**Feature Flags**、Events/Listeners、**Inertia SSR** |
| **队列与工作流** | `/lab` | `queue:work --concurrency=4`（单任务 / 延时 / 3 步 `Chain` / 5 分片 `Batch` + `Then` / 失败死信与重试）、**Durable Workflow**（`run.Do` → `run.Sleep` → `run.WaitFor` 审批唤醒，跨 Worker 重启可续跑）、`task.Run` 并发对比 + `r.Background`、令牌桶限流（`429`）、`schedule:work` 每分钟心跳 |
| **资源与追踪** | `/monitor` | 每 2s 轮询（`usePoll`）Go Heap / GC / Goroutines / SQLite 连接池 / 队列深度 + **进程内 OpenTelemetry Span 实时表** + `GET /api/metrics` |
| **认证 / 存储 / 通知** | `/security` | Session 登录/注册/退出、编译期强类型 Policy（`auth.Authorize` 区分 `401 / 403 / 200`）、`local` 文件存储上传/下载/删除、Mail + SMS 通知队列（安全 `log` 通道） |

本地预置演示账号（由 `database/seeders/seeders.go` 幂等写入）：
- 管理员：`admin@demo.local` / `password`（`is_admin = true`）
- 普通成员：`member@demo.local` / `password`（`is_admin = false`）

## 代码导览

```text
├── main.go                       # 入口与进程内 OTel TracerProvider 注册
├── bootstrap/app.go              # 应用装配（路由、中间件、Jobs/Workflows/Listeners/Schedule/Migrations）
├── routes/
│   ├── web.go                    # 4 大功能页 + 认证/队列/工作流/限流/上传路由
│   ├── api.go                    # /api/tasks、/api/metrics
│   └── channels.go               # Reverb 广播频道注册
├── models/                       # Task、TaskComment、User（含 ManageSystem Policy）、ActivityLog、UploadedFile
├── database/
│   ├── migrations/               # 6 个迁移（users/cache/jobs/tasks/workflows+features/demo_extensions）
│   ├── factories/                # 测试工厂
│   └── seeders/seeders.go        # 幂等演示数据与账号
├── handlers/
│   ├── tasks/                    # ORM + Search + Cache + Defer + Live Props
│   ├── taskcomments/             # 关联评论写入与广播
│   ├── taskcompletions/          # 状态切换
│   ├── featureflags/             # SQLite Feature Flag 开关
│   ├── lab/                      # Queue / Chain / Batch / Workflow / task.Run / RateLimit
│   ├── monitor/                  # 运行时指标、DB 连接池、OTel Spans
│   └── security/                 # Auth / Policy / Storage / Notification
├── jobs/demo_jobs.go             # ProcessDemoJob、ChainStepJob、BatchChunkJob
├── workflows/task_approval.go    # Durable Workflow 审批流
├── events/ & listeners/          # 广播事件与审计监听
├── features/features.go          # Feature Flags 定义
├── commands/schedule.go          # 每分钟心跳与 workflow:recover 调度
├── notifications/demo_alert.go   # Mail + SMS 通知
├── support/telemetry/            # 进程内 OTel Span 环形缓冲与运行时统计
├── resources/js/
│   ├── app.tsx                   # SSR 安全的 Echo Reverb + Inertia Live 配置
│   ├── components/AppShell.tsx   # 顶栏导航、WS 状态徽标、Flash 提示
│   └── pages/                    # Tasks / Lab / Monitor / Security 四个 React 页面
└── tests/feature/                # 16 个完整 Feature Tests（go test ./...）
```

## 快速启动

### 方式一：本地开发

需要 Go `1.27+` 与 Node `22+`：

```bash
cp .env.example .env
go run . key:generate
npm install
npm run build
go run . migrate
go run . db:seed
go run .
```

如需同时体验异步队列、实时广播与定时任务，可另开终端运行：

```bash
go run . queue:work --concurrency=4
go run . reverb:start
go run . schedule:work
```

运行全部测试：

```bash
go test -v ./...
npm run types:check
npm run check
```

### 方式二：Docker Compose（5 容器全栈）

```bash
cp .env.example .env
# 在 .env 中设置 APP_KEY（可通过 `go run . key:generate` 生成）
# 并配置 REVERB_HOST=reverb、INERTIA_SSR=true、INERTIA_SSR_URL=http://ssr:13714
docker compose up -d --build
```

默认仅监听 `127.0.0.1:8000`（HTTP）与 `127.0.0.1:8080`（Reverb WS），可通过环境变量 `BIND_HOST`、`APP_PORT`、`REVERB_EXTERNAL_PORT`、`VITE_REVERB_HOST`、`VITE_REVERB_PORT` 覆盖。

## 实测资源占用与并发表现（5 容器隔离栈）

测试环境：Docker 单机隔离栈（`app` 限 `1.0 CPU / 512 MiB`，`ssr` 限 `0.5 CPU / 256 MiB`，SQLite WAL 模式），共压测 **157,000+ 请求，0 错误**：

- **内存占用**：4 个 Go 容器（`app` + `worker` + `scheduler` + `reverb`）空载合计 **`19.5 MiB`**、压测峰值 **`~71 MiB`**；Node SSR 容器单占 **`38.7 → 57.1 MiB`**；5 容器合计 `58 → 128 MiB`。
- **吞吐实测**：
  - `GET /up`（纯 Go）：**`9,778 QPS`**（`c=200`, P50 `11.3ms`, P95 `64.6ms`）
  - `GET /api/tasks`（SQLite ORM + 预加载）：**`1,447 QPS`**（`c=100`, P50 `28.5ms`, P95 `293.6ms`）
  - `GET /`（Inertia + Node SSR）：**`118.2 QPS`**（`c=50`，瓶颈在 0.5 核 Node SSR）
  - `POST /tasks`（4 表并发写）：`c=5` **`108.4 QPS`**、`c=15` **`38.3 QPS`**（WAL + `busy_timeout=5000` 下 **0 锁报错**；高并发写生产需切换 PostgreSQL/MySQL + Redis）
  - `task.Run` 4 路并发子任务：串行 `444.9ms` vs 并发 `113.3ms`（**`3.93x`**）

## Laravel Go v0.1.0 Beta 实测注意点

1. **Inertia Live Props 依赖版本**：官方脚手架默认 `@inertiajs/react ^3.8.0`，需升级至 `3.11+` 并安装 `@laravel/echo-react`、`laravel-echo`、`pusher-js` 方可导入 `@inertiajs/react/echo`。
2. **`inertia.Live` vs `inertia.Lazy(...).Live(...)`**：首屏即需渲染又支持 WebSocket 刷新的 prop 应使用 `inertia.Live(val, ev)` 或 `inertia.Defer(fn).Live(ev)`；`Lazy` 首屏会省略。
3. **SSR 下的 Echo 初始化**：浏览器客户端 `configureEcho` 需用 `typeof window !== 'undefined'` 保护，避免 Node SSR 阶段报错。

## License

MIT
