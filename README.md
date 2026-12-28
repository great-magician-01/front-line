# Front-line

[![CI](https://github.com/great-magician-01/front-line/actions/workflows/ci.yml/badge.svg)](https://github.com/great-magician-01/front-line/actions/workflows/ci.yml)

Front-line 是部署在云端的个人每日新闻阅读与关注服务，与本地 NAS 上的 [Foundation](../foundation) 通过内部 API 协作。整体设计见 [Foundation × Front-line 个人智能新闻系统整体方案](../foundation/docs/news-system-solution.md)。

- **Foundation（NAS）负责可信生产**：搜索、正文抓取、AI 整理、引用校验、本地归档与上传队列。
- **Front-line（云端）负责阅读与意图收集**：按日期阅读新闻包、追溯来源、划词关注、管理一次性/持续主题，并把执行结果关联回原划词。
- 云端只保存阅读所需的 AI 整理、来源索引、划词与执行记录，不保存原始搜索响应与网页正文。

## 页面预览

| 每日阅读 | 文章与划词关注 |
| --- | --- |
| ![每日阅读](docs/screenshots/desktop-reader.png) | ![文章与划词关注](docs/screenshots/desktop-article-selection.png) |
| **我的关注** | **关注详情与执行结果** |
| ![我的关注](docs/screenshots/desktop-followups-result.png) | ![关注详情](docs/screenshots/desktop-followup-detail.png) |
| **新闻归档** | **登录** |
| ![新闻归档](docs/screenshots/desktop-archive.png) | ![登录](docs/screenshots/desktop-login.png) |

移动端（390×844）：

<img src="docs/screenshots/mobile-reader.png" alt="移动端每日阅读" width="300" /> <img src="docs/screenshots/mobile-article.png" alt="移动端文章阅读与划词高亮" width="300" />

> 截图由 Playwright 对真实构建产物与真实后端接口拍摄，测试数据是临时上传的示例新闻；实际部署后显示 Foundation 生成的内容。

## 已实现能力

- 单用户登录：Argon2id 密码哈希、数据库不透明会话令牌（只存 SHA-256）、HttpOnly / SameSite=Lax / 可配置 Secure Cookie、CSRF 保护、Origin 校验、按真实客户端 IP 的登录失败限流与 Argon2 并发保护。
- 每日阅读：最近日期侧栏、日期主标题、今日简报摘要、AI / ACG / 关注追踪分类标签、分类简报、事件列表，分类失败/部分完成状态明确展示（不会用旧内容冒充新内容）。
- 文章详情：AI 详细整理 Markdown 安全渲染（react-markdown + remark-gfm + 严格 rehype-sanitize）、来源列表外链、本地阅读进度。
- 划词关注：浏览器 Selection/Range API + 纯文本 UTF-16 偏移 + 前后文锚点；可选“次日了解一次”或“持续关注”并填写备注；已保存划词在正文中高亮（CSS Custom Highlight API）。
- 我的关注：全部/持续主题/一次性问题/已完成筛选、统计、编辑备注、暂停、恢复、取消（Radix Dialog 确认）、失败一次性关注重试、执行历史与结果内容快照。
- 历史归档：按月份分组、完整/部分完成/生成失败徽标。
- 全站搜索：按事件标题与摘要搜索当前已发布版本（Radix Dialog）。
- 内部同步 API：上传草稿（幂等/冲突检测/规范化哈希）、原子发布、关注任务拉取（一次性物化、持续关注按日物化、至少一次投递、暂停/取消过滤、历史结果摘要）、关注结果确认（发布版本与结果事件校验、幂等重复确认）。
- 安全与契约：自有 API 仅 GET/POST，GET 严格只读；其他方法 405 并带 Allow；未知 /api 不回退 SPA；内部与浏览器鉴权隔离；请求大小限制；结构化 JSON 日志不记录密钥/令牌/Cookie。
- 工程化：React + TypeScript + Vite + Tailwind + Radix + TanStack Query；Go + Chi + pgx/v5 + sqlc + golang-migrate；Vite 构建产物通过 Go embed 内嵌，生产容器只运行 Go。

## 技术栈

| 层次 | 选型 |
| --- | --- |
| 服务端 | Go 1.26.12、net/http + Chi v5、pgx/v5、sqlc、golang-migrate、log/slog、x/crypto/argon2 |
| 前端 | React 19、TypeScript 5.9、Vite 8、React Router 7、TanStack Query 5、Tailwind CSS 3、Radix UI、Lucide、react-markdown + remark-gfm + rehype-sanitize |
| 数据库 | PostgreSQL（开发验证使用 18.1；迁移按 16+ 语法编写） |
| 工具链 | Go Modules；Node.js 22 + pnpm 10.34.10；sqlc 1.30.0；ESLint 10、Prettier 3、Vitest 5、Playwright 1.66 |
| 部署 | Docker 多阶段构建、docker compose、Caddy/Nginx HTTPS 反向代理 |

## 目录结构

```text
cmd/frontline/            应用入口（加载配置、迁移、创建管理员、启动 HTTP 服务）
cmd/hash-password/        Argon2id 哈希生成与校验工具（stdin 读取密码）
internal/auth/            Argon2id 密码哈希、随机令牌、常量时间比较
internal/config/          环境变量解析与校验
internal/httpapi/         路由、方法守卫、会话/CSRF/内部令牌中间件、阅读与关注接口
internal/logging/         slog JSON 日志 + 按日期目录文件日志
internal/model/           领域与 API 数据模型
internal/store/           PostgreSQL 存储：版本、关注状态机、拉取/确认事务
internal/store/queries/   sqlc SQL 查询源文件
internal/store/sqlc/      sqlc 生成的类型安全访问代码
internal/validation/      URL 规范化、Markdown 安全校验、上传契约规范化与内容哈希
internal/testsupport/     PostgreSQL 隔离 schema 集成测试支撑
migrations/               嵌入式数据库迁移
web/                      React/Vite 前端与 Playwright 端到端测试
  src/lib/                API 客户端、日期/时区格式化、划词锚点、状态映射
  src/components/         Layout、Markdown、关注卡片、划词面板、执行历史等
  src/pages/              登录、阅读、文章、归档、关注列表、关注详情
docs/openapi.yaml         OpenAPI 3.1 全量接口契约
docs/operations.md        运维、备份与恢复说明
docs/screenshots/         真实构建产物截图
deploy/Caddyfile.example  Caddy HTTPS 反向代理示例
design/frontline-reader.html  早期高保真设计原型（不参与生产构建）
```

## 快速开始

### 环境要求

- Go 1.26.12
- Node.js 22+ 与 pnpm 10.34.10（仅前端开发/构建需要；如果本机 corepack 管理的 pnpm 不可用，可改用 `npx --yes pnpm@10.34.10 <command>`）
- 可访问的 PostgreSQL（目标账号需要能在目标数据库创建 schema、表、索引）
- 可选：Docker / Docker Compose

### 1. 配置环境变量

复制 `.env.example` 为 `.env` 并填写数据库连接：

```dotenv
TZ=Asia/Shanghai
APP_PORT=16895
LOG_LEVEL=info

DB_HOST=数据库主机
DB_PORT=5432
DB_NAME=数据库名
DB_USER=数据库用户
DB_PASSWORD=数据库密码
DB_SCHEMA=front_line_dev
DB_SSLMODE=disable
LOG_DIR=data/logs

SESSION_TTL=168h
COOKIE_SECURE=true
PUBLIC_BASE_URL=https://news.example.com
FOUNDATION_INTERNAL_TOKEN=至少32字符的高熵随机值
```

管理员账号固定为 `admin`，不需要配置 `ADMIN_USERNAME` 或 `ADMIN_PASSWORD_HASH`。数据库中不存在 `admin` 时，首次启动会：

- 通过 `crypto/rand` 生成 256 位强随机密码（43 个 URL 安全字符）；
- 仅在本次启动终端直接打印一次初始账号和密码，不写入 `app.log`；
- 仅将 Argon2id 密码哈希存入 `users` 表。

后续启动检测到已有 `admin` 时不会重新生成或修改密码，也不会撤销会话。请立即保存初始密码；Docker 等容器平台可能收集 stdout。旧版两个环境变量会被忽略，可从 `.env` 删除。

- `FOUNDATION_INTERNAL_TOKEN` 至少 32 个字符；它必须与 Foundation 的 `CLOUD_INTERNAL_TOKEN` **完全一致**。可用任意密码学随机方式生成，例如：

```powershell
[Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Maximum 256 })) -replace '[+/=]',''
```

> 当前工作区的 `.env` 已配置好数据库和 `FOUNDATION_INTERNAL_TOKEN`。旧版 `ADMIN_USERNAME`、`ADMIN_PASSWORD_HASH` 不再使用，可以删除；已有 admin 的密码不会因升级重启而变化。

### 2. 构建前端并启动

```bash
# 在 front-line 根目录
cd web
npx pnpm@10.34.10 install    # 或 pnpm install
npx pnpm@10.34.10 build      # 或 pnpm build；生成 web/dist
cd ..
go run ./cmd/frontline
```

打开 <http://localhost:16895>。应用会：

1. 加载 `.env` 并校验配置；
2. 在 `DB_SCHEMA` 中创建 schema 并执行嵌入式迁移；
3. 检测固定账号 `admin`：仅在其不存在时生成强随机初始密码、打印一次并保存 Argon2id 哈希；已有账号不做任何修改；
4. 启动 Go HTTP 服务，托管内嵌前端与 API；后台定时清理过期会话。

前端开发时可另开终端：

```bash
cd web
npx pnpm@10.34.10 dev   # http://127.0.0.1:5173，/api 代理到 http://127.0.0.1:16895
```

### 3. 配置 Foundation 对接

在 Foundation 的 `.env` 中设置（值取 Front-line 使用的同一个内部令牌）：

```dotenv
CLOUD_BASE_URL=https://news.example.com   # 或本地联调 http://<front-line-host>:16895
CLOUD_INTERNAL_TOKEN=与 FOUNDATION_INTERNAL_TOKEN 相同
```

| 阶段 | 方法 | 路径 | 请求体 |
| --- | --- | --- | --- |
| 拉取关注 | POST | /api/internal/v1/follow-runs/pull | `{"edition_date":"YYYY-MM-DD","limit":50}` |
| 上传草稿 | POST | /api/internal/v1/editions/upload | EditionPayload（schema_version、generation_id、edition_date、sections） |
| 发布版本 | POST | /api/internal/v1/editions/publish | `{"edition_date":"YYYY-MM-DD","generation_id":"..."}` |
| 确认关注 | POST | /api/internal/v1/follow-runs/ack | follow_run_id、generation_id、edition_date、status（completed / no_update / failed）、result_item_key、error_summary |

全部请求带 `Authorization: Bearer <CLOUD_INTERNAL_TOKEN>` 与 `X-Request-Id`。Front-line 的实现与 Foundation `internal/cloud/client.go` 的实际载荷兼容：

- 拉取响应返回 `{"runs":[...]}`，字段包括 follow_run_id、follow_up_id、mode、target_edition_date、selected_text、prefix、suffix、note、source_edition_date、source_item_title、history（字符串数组）、attempt_number 等。
- 上传源兼容 Foundation 附带的 `normalized_url` 字段（服务端以自身规范化结果为准并参与去重）。
- `generation_id` 存储为 1–100 位标识，同时接受 Foundation 的 UUID 与方案示例中的 ULID。
- 上传相同 `generation_id` 且内容哈希一致幂等成功；相同 `generation_id` 内容不同返回 409 `idempotency_conflict`。
- 发布为原子切换；重复发布当前版本无副作用。
- 关注确认 `completed` 要求结果版本已发布且存在 section kind=follow_up、follow_run_id 匹配的事件；同一执行记录重复确认幂等。
- 拉取为至少一次投递：未确认前再次拉取返回相同 `follow_run_id`；一次性关注失败后需浏览器 `POST /api/follow-ups/retry` 才会在下一次拉取创建新记录（attempt_number 递增）。

## 环境变量

| 变量 | 必填 | 默认 | 说明 |
| --- | --- | --- | --- |
| TZ | 否 | Asia/Shanghai | 业务时区；用于“今天”统计、日志目录日期与前端时间戳显示 |
| APP_PORT | 否 | 16895 | 监听端口；容器内固定使用 16895，Compose 宿主机映射仅绑定 `127.0.0.1` |
| LOG_LEVEL | 否 | info | debug / info / warn / error |
| LOG_DIR | 否 | data/logs | 按 YYYY-MM-DD/app.log 写入 JSON 日志，同时输出 stdout；显式设为空字符串可关闭文件日志（Docker Compose 默认覆盖为 `/app/data/logs`） |
| DB_HOST / DB_PORT / DB_NAME / DB_USER / DB_PASSWORD | 是（密码可空） | — | PostgreSQL 连接 |
| DB_SCHEMA | 否 | public | 应用 schema；启动时自动创建并执行迁移，需为合法 PostgreSQL 标识符 |
| DB_SSLMODE | 否 | disable | 传给 pgx 的 sslmode；本地/同机开发默认 disable，跨机或公网生产数据库必须改为 `require`（建议 `verify-full`） |
| UPLOAD_DIR | 否 | — | 兼容旧模板保留；云端不保存原文/上传文件，此项目前未使用 |
| SESSION_TTL | 否 | 168h | 会话绝对有效期，允许 5m–2160h |
| COOKIE_SECURE | 否 | true | 会话 Cookie 的 Secure 标记；生产 HTTPS 必须为 true，仅本地 HTTP 调试可临时 false |
| PUBLIC_BASE_URL | 否 | 空 | 对外基础地址（无 query/fragment）；用于反向代理后的 Origin 校验，生产建议配置 |
| TRUSTED_PROXY_CIDRS | 否 | 回环与私网网段 | 可信反向代理 IP/CIDR 列表（逗号分隔，支持单个 IP）。仅在直接对端属于这些网段时才解析 `X-Forwarded-For`（从右向左跳过可信代理）；设 `none` 表示完全不信转发头。默认 `127.0.0.1/32,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7` |
| FOUNDATION_INTERNAL_TOKEN | 是 | — | 内部同步 Bearer 令牌，至少 32 字符高熵随机值（`replace-with` 开头的模板占位值会被拒绝启动）；须与 Foundation 的 CLOUD_INTERNAL_TOKEN 相同 |

配置缺失或不合法时进程启动失败并给出明确提示（不打印密钥值）。`.env` 被 `.gitignore` 与 `.dockerignore` 排除，不会进入镜像；在 Linux 服务器上请执行 `chmod 600 .env` 限制本机其他用户读取。

## 前端功能与交互说明

- **登录页**：单用户账号密码登录；会话 Cookie 由服务端设置，CSRF 令牌只保存在前端内存中（通过 `GET /api/auth/me` 恢复），不写入 localStorage。
- **今日阅读 / 日期页**（/、/editions/:date）：左侧最近日期来自已发布版本；主区域显示日期、周数、阅读时长估计、今日简报摘要、分类标签、分类简报与事件列表；右侧为目录、本地阅读进度与版本信息。日期型字段用 UTC 显式格式化，时间戳统一用服务端配置时区显式格式化，不依赖浏览器本地时区。
- **失败状态**：分类 failed/partial 在“全部”标签与对应分类标签中展示明确警告与错误摘要；版本 partial/failed 显示“部分内容缺失/生成失败”徽标，不会把旧内容冒充为当天结果。
- **文章页**（/editions/:date/items/:itemId）：渲染 AI 详细整理 Markdown，来源以编号列表外链展示；在正文中选中文字后，桌面端右侧、移动端底部出现划词关注面板。锚点由“文档版本 + 事件 + 纯文本 UTF-16 偏移 + 原文 + 前后文”组成；保存后使用 CSS Custom Highlight API 高亮已保存划词，并在“本文的划词”中列出。
- **关注列表**（/follow-ups）：统计卡片、按模式/完成状态筛选、暂停/恢复/编辑备注/取消/重试。请求进行中按钮禁用并显示加载状态；错误统一以 Toast 提示。
- **关注详情**（/follow-ups/:id）：展示划词原文（高亮）、备注、创建/检查时间、执行统计、全部执行历史；已完成记录展示结果事件标题、摘要、Markdown 详细整理与来源；无新进展记录明确说明不会发布重复内容。
- **归档**（/archive）：按月份分组，每行显示日期、星期、简报标题、事件/关注/来源数量与完整度徽标。
- **搜索**：头部搜索按钮打开 Radix Dialog，实时查询已发布事件标题与摘要。
- **账号菜单**：显示用户名与时区；退出登录会撤销服务端会话并清理查询缓存。
- **响应式与可访问性**：390px 移动端导航保持单行不换行；触屏划词面板为底部抽屉；控件保留可见焦点环，动画遵循 `prefers-reduced-motion`。

## API 概览

完整字段、校验规则与响应定义见 [docs/openapi.yaml](docs/openapi.yaml)（OpenAPI 3.1，已通过 Redocly 校验）。所有接口仅允许 GET/POST；其他方法返回 405 并带 `Allow` 响应头。

### 浏览器 API（会话 Cookie；POST 还需 X-CSRF-Token）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /api/health | 存活检查（免登录） |
| GET | /api/ready | 数据库就绪检查（免登录） |
| POST | /api/auth/login | 登录并设置会话 Cookie、返回 CSRF 令牌；连续失败返回 429 + Retry-After |
| GET | /api/auth/me | 当前用户、CSRF 令牌、时区、会话过期时间（只读） |
| POST | /api/auth/logout | 退出并撤销会话 |
| GET | /api/editions?limit=&offset= | 已发布新闻包列表 |
| GET | /api/editions/{date} | 当前发布版本详情 |
| GET | /api/search?q= | 搜索当前发布版本事件 |
| GET | /api/follow-ups?limit=&offset= | 关注列表与统计（只读，不物化任务；`stats` 为全量统计，不受 `limit`/`offset` 影响） |
| POST | /api/follow-ups | 创建划词关注（client_request_id 幂等） |
| GET | /api/follow-ups/{id} | 关注详情与执行历史（只读） |
| POST | /api/follow-ups/update | action：update_note / pause / resume / cancel |
| POST | /api/follow-ups/retry | 允许失败的一次性关注在下一次拉取时新建执行记录 |

### 内部 API（Authorization: Bearer）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/internal/v1/editions/upload | 上传草稿版本；相同 generation_id 同内容幂等、不同内容 409 |
| POST | /api/internal/v1/editions/publish | 原子发布并切换当前版本；重复发布无副作用 |
| POST | /api/internal/v1/follow-runs/pull | 物化并返回待执行关注任务（至少一次投递） |
| POST | /api/internal/v1/follow-runs/ack | 确认 completed / no_update / failed |

错误统一为：

```json
{
  "error": {
    "code": "state_conflict",
    "message": "已结束的关注不能修改备注",
    "request_id": "..."
  }
}
```

常见状态码：400 字段/JSON 错误；401 未认证/凭证错误；403 CSRF 或 Origin 校验失败；404 资源不存在；405 方法不允许；409 幂等键冲突或状态冲突；413 请求体过大；422 内容校验失败（无效引用、未发布结果、危险 Markdown、非法 URL、无效锚点等）；429 登录尝试过快；5xx 服务端错误。

## 数据模型与状态机

- **发布版本**：edition_versions.generation_id 为主键；content_hash 为规范化载荷（输入顺序、UTC 时间、来源规范化 URL）的 SHA-256；同一版本幂等比较不依赖 JSON 字段顺序或时区写法。editions.current_version_id 指向当前发布版本；旧版本与旧事件 ID 永久保留，供旧划词引用。
- **内容完整度**：各分类全 ready → complete；任一 partial/failed → partial；全部 failed → failed。上传初始版本状态分别为 draft/partial/failed，发布后为 published，并保留 content_status 供页面展示。
- **一次性关注（once）**：主题 pending → completed / cancelled；执行记录 pending → completed / no_update / failed。
  - 首次拉取物化执行记录（attempt 1）；确认 completed/no_update 后主题完成并归档；failed 后主题保持 pending 且不会自动重试；浏览器请求重试后下一次拉取新建执行记录并递增 attempt；取消后不再创建任务，历史保留。
- **持续关注（continuous）**：主题 active ↔ paused，active/paused → cancelled；每个目标日期最多一条当日执行记录。
  - 有进展：结果事件进入当日 follow_up 分类；无进展：记录 no_update，不重复发布旧内容；暂停后不创建/不投递任务，恢复后继续（已物化但未确认的 pending 任务会在恢复后重新投递，保持至少一次语义）；取消后不再创建任务。
- **划词锚点**：保存在 follow_ups 的 document_version_id + item_id + selected_text + prefix + suffix + start_offset + end_offset；偏移为事件渲染正文纯文本的 UTF-16 偏移。服务器校验版本已发布且事件属于该版本；不依赖易变的 HTML DOM 结构。
- **会话**：sessions 存 token_hash（SHA-256）、csrf_token 与 expires_at；Cookie 只持有随机不透明令牌。密码更改或退出登录会删除会话；后台每小时清理过期记录。

## 安全说明

- 密码永不以明文存储，数据库仅保存 Argon2id PHC 哈希；初始明文密码只在首次创建 admin 时直接输出到启动终端一次。登录失败不区分用户名或密码错误；用户不存在时也执行一次 Argon2 验证以降低枚举时序差异。
- 会话 Cookie：HttpOnly、SameSite=Lax、Secure（由 COOKIE_SECURE 控制，生产必须 true），Path=/，绝对过期时间。
- 登录防滥用：失败限流按真实客户端 IP（不含用户名），在可信代理（`TRUSTED_PROXY_CIDRS`）之后从右向左解析 `X-Forwarded-For` 以防伪造左端条目；用户名最长 64 字符；Argon2id 校验由并发信号量保护（默认 4 并发，满载立即返回 429 + `Retry-After` 且不消耗该 IP 失败配额）；限流器内存条目有硬上限。
- CSRF：所有使用 Cookie 鉴权的 POST 校验 X-CSRF-Token（按会话存储的值，常量时间比较）；API 层校验 Origin / Sec-Fetch-Site 必须同源（PUBLIC_BASE_URL 可补充代理后的合法来源）。
- 内部 API 与浏览器 API 凭证完全隔离：内部只接受高熵 Bearer（常量时间比较，缺失配置时 503 fail-closed），Cookie 无法调用；内部令牌不能访问浏览器 API。
- 上传内容视为不可信：严格 JSON 字段校验、请求体上限 8 MiB、URL 仅允许 http/https 且拒绝凭据/控制字符、拒绝原始 HTML 脚本标签/标签内事件属性与非 HTTP(S) Markdown 链接（忽略围栏代码块与行内代码中的代码示例，避免技术文章误报）；前端渲染用严格 rehype-sanitize schema（仅允许安全标签与 http/https 链接，剥离脚本、iframe、表单、图片、事件属性等）并对所有外链加 noopener noreferrer nofollow。
- 响应头：Content-Security-Policy（default-src 'self'、script-src 'self'、禁 object/base、frame-ancestors 'none'）、X-Content-Type-Options: nosniff、X-Frame-Options: DENY、Referrer-Policy: same-origin、Strict-Transport-Security（`COOKIE_SECURE=true` 时）、Permissions-Policy 限制摄像头/麦克风/定位；API 响应 Cache-Control: no-store。
- 常规日志不记录 API Key、令牌、Cookie、密码或连接串；访问日志只记录方法、路径、状态码、耗时与 request_id。初始 admin 密码是唯一例外：它绕过日志器直接写 stdout 一次，不进入 app.log，但容器平台可能收集 stdout。
- 云端数据库不保存原始搜索响应与网页全文。

## 测试与质量检查

### 持续集成（GitHub Actions）

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) 在推送到 `master`、所有 Pull Request 及手动触发时运行：

| Job | 内容 |
| --- | --- |
| `backend` | `gofmt` 检查、`go vet`、`go test ./...`（PostgreSQL 16 service；`FRONTLINE_DB_TESTS=1` 运行隔离 schema 的集成测试） |
| `frontend` | `pnpm typecheck` / `lint` / `format:check` / `test` / `build`，并用 Redocly 校验 `docs/openapi.yaml`；上传 `web/dist` 供 E2E 复用 |
| `e2e` | 用前端构建产物编译 Go 二进制，启动真实服务并运行 Playwright（Chromium）全流程测试 |
| `docker` | `docker build` 验证多阶段镜像可构建（不推送） |

CI 使用临时 PostgreSQL 服务与仅用于测试的占位配置，在 runner 内创建被忽略的 `.env`，不需要配置任何 Repository secrets。E2E 所需的初始管理员密码由 CI 从首次启动的标准输出中读取，仅在该 Job 内使用。

### 后端

```bash
# 单元测试（不依赖数据库，集成测试自动跳过）
go test ./...

# 完整测试（包含 PostgreSQL 集成测试；需要已配置的 .env）
$env:FRONTLINE_DB_TESTS='1'; go test ./...
```

集成测试为每个测试创建随机隔离 schema（front_line_it_*），执行迁移并在结束后 DROP SCHEMA ... CASCADE，不污染 DB_SCHEMA。测试使用独立的临时管理员密码哈希，不依赖 .env 中的真实密码。覆盖：认证/会话、配置校验、URL 规范化与 Markdown 安全、上传规范化与内容哈希、版本上传幂等/冲突/发布切换/部分完成与失败状态、一次性关注完整生命周期与重试 attempt 递增、持续关注按日物化/暂停恢复取消/至少一次投递、结果确认引用校验与重复确认；HTTP 层覆盖 GET/POST 方法约束与 Allow、未知 API 404 与 SPA 回退、安全头与请求 ID、登录/Secure Cookie/CSRF/Origin/限流、内部与浏览器鉴权隔离、日志不含密钥、Foundation 真实载荷形状的完整同步与阅读闭环、部分完成分类展示、上传大小限制与严格字段校验。

### 前端

```bash
cd web
npx pnpm@10.34.10 typecheck   # tsc --noEmit
npx pnpm@10.34.10 lint        # ESLint 10 flat config
npx pnpm@10.34.10 test        # Vitest + React Testing Library
npx pnpm@10.34.10 build       # 类型检查 + Vite 生产构建
npx pnpm@10.34.10 format:check
```

覆盖：显式时区日期/时间格式化与跨时区“今天/昨天”判断；划词 Range 捕获、空白裁剪、偏移映射与回退；Markdown 安全渲染（脚本文本、危险协议链接、图片与原始 HTML 剥离）；关注卡片状态与操作按钮；划词面板模式切换、备注与回调。

### 端到端（Playwright）

E2E 需要运行中的应用、可登录账号与内部令牌；测试会向目标数据库上传示例新闻包与关注结果，请**使用一次性测试 schema/数据库**，不要指向生产数据库。

终端 A（启动测试服务，使用独立 schema）：

```powershell
$env:DB_SCHEMA='front_line_e2e'; $env:APP_PORT='16901'; go run ./cmd/frontline
```

终端 B（运行测试）：

```powershell
cd web
$env:E2E_BASE_URL='http://localhost:16901'
$env:E2E_USERNAME='admin'
$env:E2E_PASSWORD='你的管理员密码'                                  # 必填，未设置时测试自动 skip
$env:E2E_INTERNAL_TOKEN='与 .env 中 FOUNDATION_INTERNAL_TOKEN 相同'  # 必填
$env:E2E_CHANNEL='msedge'                                          # 使用已安装 Edge；或先 pnpm exec playwright install chromium 后省略
$env:E2E_ARTIFACTS_DIR='../docs/screenshots'                        # 可选：保存截图
npx pnpm@10.34.10 e2e
```

E2E 场景：登录 → 阅读（检查简报、分类、来源与 1280×720 布局）→ 打开文章 → 正文划词 → 选择持续关注并填写备注 → 保存并验证“本文的划词” → 我的关注暂停/恢复 → 关注详情空历史 → 用内部 API 模拟 Foundation 拉取、上传结果版本、发布并确认 → 详情展示结果与来源 → 移动端 390×844 截图 → 归档 → 取消关注（确认历史保留）→ 退出登录。

### OpenAPI 校验

```bash
npx --yes @redocly/cli@latest lint docs/openapi.yaml
```

## Docker 部署

```bash
docker compose up -d --build
docker compose logs -f front-line
```

- 第一阶段使用 node:22-bookworm-slim + pnpm 10.34.10 构建前端；第二阶段使用 golang:1.26.12-bookworm 静态编译并内嵌 web/dist；运行阶段为 debian:bookworm-slim，只包含 Go 二进制、CA 证书、时区数据与 curl（健康检查），以非 root 用户运行，不安装 Node.js。
- 容器内固定监听 16895；Compose 宿主机端口映射仅绑定 `127.0.0.1`（端口由 .env 的 APP_PORT 决定，公网无法绕过反代直连应用端口）。容器化 Caddy 在同一 Docker 网络中经 `front-line:16895` 直连应用容器，无需宿主机端口暴露。./data 挂载到 /app/data 保存日志。.env 通过 env_file 注入，不打进镜像。
- 默认 docker-compose.yml 只管理应用，复用现有 PostgreSQL。没有可用实例时使用可选数据库文件（需在 .env 设置 DB_HOST=postgres 与 DB_PASSWORD）：

```bash
docker compose -f docker-compose.yml -f docker-compose.postgres.yml up -d --build
```

- 该文件使用命名卷保存 PostgreSQL 数据；备份与恢复方法见 [docs/operations.md](docs/operations.md)。
- 生产 HTTPS 参考 [deploy/Caddyfile.example](deploy/Caddyfile.example)，将域名反代到 front-line:16895（示例显式设置 `X-Forwarded-For` 供按 IP 登录限流）；不使用 Caddy 时复用现有 Nginx 并传递 `Host`、`X-Forwarded-Proto` 与 `X-Forwarded-For`。
- 健康检查：GET /api/ready（镜像 HEALTHCHECK 与 Compose healthcheck 均已配置）。
- **说明**：本交付环境未安装 Docker，因此 Dockerfile 与 Compose 未在本机实际构建镜像；在目标服务器首次部署前请执行 docker compose build 验证。Go 二进制、前端构建、数据库迁移、集成测试与浏览器 E2E 已在本机直接运行验证。

## 修改管理员密码

应用重启不会覆盖已有 admin 密码。需要改密时，先生成新的 Argon2id 哈希（密码从 stdin 读取，不出现在命令行参数中）：

```bash
echo 'new-strong-password' | go run ./cmd/hash-password
```

`cmd/hash-password` 是独立哈希工具；其 `-verify` 仍可读取显式提供的 `ADMIN_PASSWORD_HASH` 做校验，但 front-line 服务不会再读取该变量。

再通过 PostgreSQL 客户端连接目标数据库，在**一个事务**中执行以下 SQL。先把 schema 改为 `DB_SCHEMA` 的实际值，再把占位文本替换为上一步生成的完整 PHC 哈希：

```sql
SET search_path TO front_line_dev;
BEGIN;
UPDATE users
SET password_hash = '替换为完整的 Argon2id PHC 哈希', updated_at = now()
WHERE username = 'admin';
DELETE FROM sessions
USING users
WHERE sessions.user_id = users.id AND users.username = 'admin';
COMMIT;
```

这会撤销该账号的所有现有会话，之后使用新密码登录即可。无需重启应用，也不要再把哈希写回 `.env`。

## 备份与恢复

详见 [docs/operations.md](docs/operations.md)：包含 PostgreSQL 逻辑备份、恢复步骤、备份边界、日志监控、升级与回滚建议及安全清单。

## 已知边界与说明

- 首版为单用户系统，不提供注册、用户管理、角色权限或多租户；内部 API 拉取关注任务时使用库中最早创建的用户（即唯一管理员）。
- 云端不保存原始抓取正文或搜索响应；仅保存发布版本的 AI 整理 Markdown、来源与关注数据。
- 不提供物理删除关注/版本的 API：暂停与取消为状态命令，发布版本不可变，旧版本与执行历史保留。
- 不实现每日调度、搜索、抓取或大模型生成（由 Foundation 负责）；不依赖 Redis、消息队列或向量数据库。
- 搜索仅覆盖当前已发布版本的事件标题与摘要，不做全文检索。
- docs/screenshots/ 中的页面截图使用测试示例新闻，仅用于展示真实 UI 布局与交互状态。
