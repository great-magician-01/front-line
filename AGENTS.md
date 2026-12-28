# AGENTS.md

Front-line：部署在云端的个人每日新闻阅读与关注服务（Go 后端 + React 前端），与本地 NAS 上的 Foundation 通过内部 API 协作。完整说明见 `README.md`，接口契约见 `docs/openapi.yaml`。

## Setup commands

工具链：Go 1.26.12、Node.js 22、pnpm 10.34.10、PostgreSQL 16+；`sqlc` 需单独安装（生成代码头部记录为 v1.30.0）。`pnpm` 不可用时用 `npx --yes pnpm@10.34.10 <命令>` 代替。

- 安装前端依赖：`cd web && npx --yes pnpm@10.34.10 install`
- 启动后端：`go run ./cmd/frontline`（读取根目录 `.env`，默认 http://localhost:16895）
- 前端开发服务器：`cd web && npx --yes pnpm@10.34.10 dev`（http://127.0.0.1:5173，`/api` 代理到 16895）
- 构建前端：`cd web && npx --yes pnpm@10.34.10 build` → 产出 `web/dist`
- 编译校验后端：`go build ./...`（不产出二进制；镜像与 CI 的打包方式见 `Dockerfile`、`.github/workflows/ci.yml`）
- 容器部署：`docker compose up -d --build`

## Project layout

- `cmd/frontline/` — 应用入口（配置、迁移、初始化 admin、HTTP 服务）
- `cmd/hash-password/` — Argon2id 哈希生成/校验工具（密码从 stdin 读取）
- `internal/httpapi/` — 路由、方法守卫、会话/CSRF/内部令牌中间件、阅读与关注接口
- `internal/store/` — PostgreSQL 存储与关注状态机；`queries/` 是 sqlc 源文件，`sqlc/` 是生成代码
- `internal/{auth,config,logging,model,validation}/` — 密码哈希、配置解析、slog 日志、数据模型、上传校验
- `internal/testsupport/` — 集成测试用的隔离 schema 支撑
- `migrations/` — golang-migrate 嵌入式迁移（`NNNNNN_name.up.sql` / `.down.sql`）
- `web/` — React 19 + TypeScript + Vite 前端；`web/dist` 由 `go:embed` 内嵌并随源码提交
- `docs/` — `openapi.yaml` 契约、`operations.md` 运维说明、`screenshots/`
- `deploy/` — Caddy 反向代理示例

## Code style

- Go：`gofmt`（CI 检查 `cmd internal migrations`）+ `go vet ./...`
- TypeScript：`strict`、`noUnusedLocals`、`noUnusedParameters`（`web/tsconfig.json`）
- Prettier：无分号、单引号、120 列、trailing comma（`web/.prettierrc.json`）；ESLint flat config（`web/eslint.config.js`）
- `internal/store/sqlc/` 是 sqlc 生成代码（`DO NOT EDIT`）：改 `internal/store/queries/*.sql` 或迁移后用 `sqlc generate` 重新生成；`sqlc.yaml` 显式列出迁移文件，新增迁移要同步加入
- 文档与用户可见文案用中文；改接口时同步更新 `docs/openapi.yaml`

## Testing instructions

- 后端单元测试：`go test ./...`（无数据库时集成测试自动 skip）
- 后端集成测试（PowerShell）：`$env:FRONTLINE_DB_TESTS='1'; go test -count=1 -timeout 10m ./...`（需要根目录 `.env` 与可访问的 PostgreSQL；每个测试用独立 schema `front_line_it_*`，结束即 DROP）
- 前端检查（在 `web/` 下）：`typecheck`、`lint`、`format:check`、`test`、`build`
- E2E：`npx --yes pnpm@10.34.10 e2e`（Playwright，需要运行中的服务；必填 `E2E_PASSWORD`、`E2E_INTERNAL_TOKEN`，可选 `E2E_BASE_URL`、`E2E_CHANNEL`、`E2E_ARTIFACTS_DIR`；会向目标库写入示例数据，务必用一次性 schema）
- 契约校验：`npx --yes @redocly/cli@2.99.0 lint docs/openapi.yaml`
- 测试位置：Go 单元 `*_test.go`、数据库集成 `*_integration_test.go`；前端 `web/src/**/*.test.ts(x)`；E2E `web/e2e/`
- 新增行为要补测试；提交前上述检查需与 CI 一致全绿

## PR & commit conventions

- 默认分支 `master`；CI（`.github/workflows/ci.yml`）在推送到 `master` 与所有 PR 上运行 backend / frontend / e2e / docker 四个 job
- 提交信息沿用 Conventional Commits（现有：`chore:`、`ci:`）
- 前端源码改动后必须重新 `build` 并提交 `web/dist`，否则嵌入产物与源码不一致

## Security

- 不提交密钥：`.env` 已被 `.gitignore` 与 `.dockerignore` 排除；`FOUNDATION_INTERNAL_TOKEN` 等令牌不得写入代码、文档、日志或测试快照
- 上传内容视为不可信：保持服务端 URL/Markdown 校验与前端严格 `rehype-sanitize` 白名单，不要放宽
- 浏览器 API（Cookie + `X-CSRF-Token`）与内部 API（`Authorization: Bearer`）凭证必须保持隔离
- 日志不记录令牌、Cookie、密码、连接串；初始 admin 密码只在首次启动时打印一次
