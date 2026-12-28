# Front-line 运维、备份与恢复

本文档补充 [README](../README.md) 中的部署说明，覆盖云服务器上 Front-line 的日常运行与故障恢复。整体架构与接口契约见 [Foundation × Front-line 个人智能新闻系统整体方案](../../foundation/docs/news-system-solution.md)。

## 运行形态

- 应用是一个 Go 二进制（`/app/frontline`），内嵌了 Vite 构建的 React 静态资源和 PostgreSQL 迁移文件，容器内不运行 Node.js。
- 应用启动时自动创建 `DB_SCHEMA` 并执行嵌入式迁移；迁移记录保存在同一 schema 下的 `schema_migrations` 表。
- 管理员账号固定为 `admin`。进程启动时仅在数据库没有该账号时初始化：使用 `crypto/rand` 生成 256 位强随机密码，明文只在启动终端直接打印一次，数据库保存 Argon2id 哈希。已有账号的密码和会话不会因重启而改变；旧版 `ADMIN_USERNAME` / `ADMIN_PASSWORD_HASH` 不再生效。
- 首次凭据输出与 admin 插入在同一数据库事务中完成；若终端输出失败，插入会整体回滚，其他并发启动进程或后续重启可以重新初始化。若输出成功但提交失败，终端会追加要求丢弃刚才凭据的警告。终端阻塞会延长初始化事务及竞争启动的等待，部署时应确保 stdout 可写。
- 默认监听 `16895` 端口（容器内），生产环境由 Caddy/Nginx 在 HTTPS 443 端口反向代理，不对公网直接暴露应用端口。
- `GET /api/health` 用于存活检查，`GET /api/ready` 会检查数据库连接；两者都不需要登录。

## 推荐部署拓扑

1. **复用已有 PostgreSQL**（默认）：在 `.env` 中填写云服务器已有实例或托管数据库的连接信息，`DB_HOST` 不能是容器内的 `127.0.0.1`。主 `docker-compose.yml` 只启动应用。
2. **随 Compose 部署 PostgreSQL**：没有可用实例时使用 `docker-compose.postgres.yml`，并把 `DB_HOST=postgres`、`DB_PASSWORD` 等写入 `.env`。数据落盘在命名卷 `docker-compose_postgres_front_line_pgdata`（以实际项目名为前缀），升级前应先备份。
3. **HTTPS 反向代理**：参考 `deploy/Caddyfile.example` 配置 Caddy；若 Caddy 运行在容器中并加入同一 Docker 网络，用服务名 `front-line:16895` 直连容器；若 Caddy/Nginx 在宿主机上，反代到 `127.0.0.1:16895`（Compose 默认只映射到 `127.0.0.1`，公网无法直连应用端口）。反代必须透传原始 `Host`（Caddy 默认透传；Nginx 需显式配置 `proxy_set_header Host $host;`）并传递 `X-Forwarded-Proto` 与 `X-Forwarded-For`。`PUBLIC_BASE_URL` 设置为对外 HTTPS 基础地址（如 `https://news.example.com`），会参与浏览器 POST 的 Origin 校验。Nginx 最小代理头配置：

```nginx
proxy_set_header Host $host;
proxy_set_header X-Forwarded-Proto $scheme;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Real-IP $remote_addr;
```

后端登录按真实客户端 IP 限流依赖 `X-Forwarded-For`（默认信任回环与私网代理网段，建议生产用 `TRUSTED_PROXY_CIDRS` 收紧为实际代理 IP/CIDR）。

生产环境 `.env` 必须保持 `COOKIE_SECURE=true`，建议设置 `PUBLIC_BASE_URL=https://实际域名` 并执行 `chmod 600 .env`。若 PostgreSQL 不在本机/同一 Docker 内部网络，`DB_SSLMODE` 必须设为 `require`（推荐 `verify-full`）。`FOUNDATION_INTERNAL_TOKEN` 不能保留 `.env.example` 的 `replace-with...` 占位值（启动会拒绝）。

## 数据库备份与恢复

备份重点是：发布版本（`edition_versions` / `edition_sections` / `edition_items` / `edition_item_sources`）、划词与关注意图（`follow_ups`）、执行记录（`follow_up_runs`）以及账号（`users` / `sessions`）。会话表可以在恢复后清空，用户只需重新登录。

### 逻辑备份（推荐至少每日一次）

使用与本应用数据库版本匹配的 PostgreSQL 客户端（示例中 schema 为 `front_line_dev`，请按 `.env` 的 `DB_SCHEMA` 替换）：

```bash
# 仅备份 Front-line 的 schema，包含结构与数据
pg_dump "postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require" \
  --schema=front_line_dev --format=custom --file=front-line-$(date +%Y%m%d).dump

# 校验备份可读
pg_restore --list front-line-$(date +%Y%m%d).dump | head
```

如果使用随 Compose 部署的 PostgreSQL，可在容器内执行：

```bash
docker compose exec postgres pg_dump -U "$DB_USER" -d "$DB_NAME" \
  --schema=front_line_dev --format=custom > front-line-$(date +%Y%m%d).dump
```

将备份文件复制到云服务器之外的对象存储或异地机器，至少保留 14 天，并定期做一次恢复演练。

### 恢复

```bash
# 建议先停止应用，避免恢复过程中写入
docker compose stop front-line

# 恢复前先确认目标 schema 存在；pg_restore 不会创建 schema 本身
psql "postgres://USER:PASSWORD@HOST:5432/DBNAME" -c 'CREATE SCHEMA IF NOT EXISTS front_line_dev;'

pg_restore "postgres://USER:PASSWORD@HOST:5432/DBNAME" \
  --schema=front_line_dev --clean --if-exists --no-owner \
  --dbname=DBNAME front-line-$(date +%Y%m%d).dump

docker compose start front-line
curl -fsS https://news.example.com/api/ready
```

恢复后旧会话仍可能有效（如果未清理 `sessions`）；如怀疑会话泄漏，可执行 `TRUNCATE sessions;` 并让用户重新登录。划词锚点绑定的是原发布版本，恢复旧版数据库只会回退到当时的关注状态与结果。

### 无备份时的可恢复边界

- `front_line_dev` 被清空时，应用启动会重新建表、创建管理员账号并在终端打印一次新的初始密码，但**历史新闻包、划词与关注不会自动从 Foundation 恢复**。Foundation 的 outbox 会重传尚未确认的版本；已确认的历史需要从 Foundation 本地归档重新生成/上传。
- Foundation 的本地原始材料是最终依据；云端不是原文备份。

## 日志与监控

- 应用日志为 JSON 行，同时输出到容器 stdout 与 `LOG_DIR/YYYY-MM-DD/app.log`。Docker 侧可用 `docker compose logs -f front-line` 查看。
- 每条 API 日志包含 `request_id`、方法、路径、状态码与耗时；与 Foundation 联调时可用 `X-Request-Id` 在两端的日志中关联同一请求。
- 常规日志不记录密码、会话 Cookie、CSRF 令牌、内部服务令牌或数据库连接串。首次创建 admin 的初始密码会绕过 JSON 日志器直接写 stdout 一次，不进入 app.log；Docker 等平台可能收集 stdout，应及时保存并妥善处理。排查问题时不要打开访问日志以外的请求体副本。
- 建议对 `/api/ready` 做外部拨测（每 30–60 秒），对 `/api/ready` 非 200 与容器重启次数设置告警。

## 发布与升级

1. 备份数据库。
2. 拉取新代码后执行 `docker compose up -d --build`（确保构建镜像为 Go 1.26.12+ 以包含标准库安全修复）；迁移在应用启动时自动执行。迁移 `000002` 会删除从未被读取的冗余 `edition_versions.payload` JSONB 列，并把结果引用外键调整为 `ON DELETE NO ACTION`（与不可变版本保留策略一致），不影响阅读或查询数据。
3. 观察 `docker compose logs -f front-line` 与 `/api/ready`。
4. 已有 admin 的密码不会因升级或重启而被重置；如需改密，按 README 的数据库事务流程更新哈希并撤销会话。

回滚镜像前请注意：数据库迁移默认只向前执行；如果新版本包含不可逆的 schema 变更，应先恢复升级前的数据库备份再回滚应用。

## 安全清单

- 全站 HTTPS，`COOKIE_SECURE=true`，`PUBLIC_BASE_URL` 使用最终域名。
- 应用端口不对公网暴露：`docker-compose.yml` 仅映射到 `127.0.0.1`，服务器安全组/防火墙也不放行 16895。部署后从外网机器执行 `curl -m 5 http://<服务器公网IP>:16895/api/health` 应超时或拒绝连接（注意 Docker 发布的端口可能绕过宿主机 UFW INPUT 规则，因此不能只靠 UFW 判断）。
- 反向代理后登录限流依赖真实客户端 IP：确认 `TRUSTED_PROXY_CIDRS` 覆盖实际代理地址（默认含回环与常见 Docker/私网段；公网安全部署建议收紧为实际代理 IP 网段，若直连无代理可设 `none`）。
- `FOUNDATION_INTERNAL_TOKEN` 只存在于服务器 `.env`（权限 `0600`）或秘密管理机制中，使用非占位的强随机值，不入库、不进镜像、不进日志；admin 只在数据库保存 Argon2id 哈希。`.env` 已被 `.gitignore` 与 `.dockerignore` 排除。
- Foundation 与 Front-line 使用相同的高熵 `CLOUD_INTERNAL_TOKEN` / `FOUNDATION_INTERNAL_TOKEN`，并且只通过 HTTPS 调用 `/api/internal/v1/*`。
- 内部 API 只接受 Bearer 服务令牌，浏览器 Cookie 不能调用；浏览器 API 只接受会话 Cookie + CSRF 请求头，内部令牌不能代替登录。
- 数据库账号使用最小权限，仅能访问目标数据库/schema；数据库不对公网开放或要求 TLS（`DB_SSLMODE=require` 或更严格）。
