# 运行手册

从仓库根目录执行命令。默认配置供本机使用，服务启动后页面和 API 都通过同一个 Caddy 网关访问。Nuxt 在服务端渲染时通过内部网络读取 Go API。浏览器访问 `/api/*` 时由网关直接转给 Go。

## 首次配置

运行 `./scripts/up.sh --init` 生成 `.env`。已存在的文件会保留。初始化时用 OpenSSL 分别生成 PostgreSQL 与 Redis 的密码，勿将真实配置、备份或恢复码提交到 Git。

| 环境变量 | 默认值 | 用途 |
| --- | --- | --- |
| `BIND_ADDR` | `127.0.0.1` | 监听的宿主机地址 |
| `HTTP_PORT` / `HTTPS_PORT` | `3188` / `3443` | 映射网关端口。默认站点只启用 HTTP |
| `SITE_ADDRESS` | `:80` | Caddy 站点地址，使用域名时填写完整主机名 |
| `COOKIE_SECURE` | `false` | 只通过 HTTPS 发送会话 Cookie 时设为 `true` |
| `SEED_DEMO` | `true` | 在当前数据库中初始化一次示例内容。改为 `false` 会阻止后续初始化，已创建的内容会保留 |
| `POSTGRES_PASSWORD` / `REDIS_PASSWORD` | 随机生成 | 服务间认证。已有数据库卷的密码需在 PostgreSQL 内同步修改 |
| `S3_ENDPOINT` | 空 | 留空时图片和视频保存在 `files` 数据卷 |
| `S3_BUCKET` / `S3_ACCESS_KEY` / `S3_SECRET_KEY` | 空 | 私有存储桶与访问凭据，API 和 Worker 共用 |
| `S3_SECURE` | `true` | S3 使用 TLS |

`./scripts/up.sh` 会按顺序检查依赖、执行 Goose 迁移、启动 API、媒体处理进程、Nuxt 和 Caddy。常用检查命令如下。

```sh
docker compose ps
curl -fsS http://127.0.0.1:3188/api/health
docker compose logs --tail=60 api worker web gateway
```

首次注册时保存恢复码。忘记密码时在登录框使用恢复码重设密码，保存新生成的恢复码。管理员需先注册，再在宿主机上运行 `docker compose exec api /app/server promote your_name`。管理员刷新后在头像菜单中可进入管理页。示例作者没有密码，也不能提升为管理员。

## 如果要绑定域名

将域名的 DNS 指向运行 Docker 的主机，确认该主机可以对外提供 80 和 443 端口。将下面的域名替换为自己的域名，更新 `.env` 中相应的设置，再运行 `./scripts/up.sh`。Caddy 会申请和续期证书，数据保存在 `caddy_data` 卷。

```dotenv
BIND_ADDR=0.0.0.0
HTTP_PORT=80
HTTPS_PORT=443
SITE_ADDRESS=forum.example.org
COOKIE_SECURE=true
```

数据库、Redis、API 和 Worker 默认在 Compose 内网中。网关根据直连来源设置 `X-Real-IP`，Go 只在 `BEHIND_GATEWAY=true` 的内部部署中使用该值。如在 Caddy 前加入其他反向代理，应同时核对真实来源的转发与信任范围。

## 附件和备份

- 本机模式将原图、缩略图和转码结果存入 `files` 卷，数据库保存引用关系和访问权限。图片和视频经 API 鉴权读取。同一张图片如果也附加在公开文章中，公开文章的读者可以查看它。
- 对象存储模式需要提前创建私有桶，填写类似 `storage.example.org:9000` 的地址，省略协议前缀。API 和 Worker 需要读、写和删除对象的权限。切换存储方式前，应将已有文件按原对象键复制到新存储。
- PostgreSQL 卷保存账号、文章、附件元数据、版本和互动。Redis 卷保存任务队列与频率计数。执行 `docker compose down -v` 会删除站点的数据卷，日常停止使用 `docker compose stop`。
- 备份时先确认媒体任务完成，暂停写入，另存数据库和整个文件目录。对象存储模式请备份存储桶。妥善保存 `.env` 和证书数据，并在独立环境定期验证还原流程。

以下示例适用于本机文件存储，备份落在仓库之外。保留 `db`、`cache` 和 `api` 容器，停止外部访问与媒体任务后再复制数据。

```sh
umask 077
backup="$(mktemp -d "$HOME/emt-backup.XXXXXXXX")"
docker compose stop gateway worker web
docker compose exec -T db pg_dump -U emt -d emt -Fc > "$backup/emt.dump"
docker compose cp api:/data "$backup/files"
cp .env "$backup/.env"
docker compose up -d --wait
echo "$backup"
```

## 本地开发

需要 Go 1.26、Node.js 24.15 以上、npm、Docker Compose v2.20.2 以上和 OpenSSL。`--dev` 的项目名为 `emt-forum`，完整站点为 `emt-forum-site`。两者数据分开。以下步骤在使用默认生成配置的本地环境执行。

```sh
./scripts/up.sh --dev
npm --prefix frontend ci
```

在三个终端分别执行以下命令。

```sh
./scripts/dev-api.sh
./scripts/dev-worker.sh
npm --prefix frontend run dev -- --host 127.0.0.1 --port 3118
```

- [开发页面](http://127.0.0.1:3118) 通过 Nuxt 转发到 [开发 API](http://127.0.0.1:8711/api/health)。开发库和缓存分别监听本机 55437、56379 端口。
- 图片写入 `backend/data`。Worker 在容器内使用 FFmpeg 与 libvips，和开发 API 共用本地目录。等待 API 首次迁移完成后再启动 Worker。
- 修改 [接口定义](openapi.yaml) 后执行 `npm --prefix frontend run api`，将生成的 `frontend/app/types/openapi.ts` 一并提交。前端对写请求携带可选的 `X-EMT-Account` 账号编号。若另一标签页改变了会话，服务端会拒绝过期请求，避免写到其他人名下。
- 停止三个终端中的进程后，运行 `docker compose -f compose.yaml -f compose.dev.yaml stop` 停止开发依赖。

## 测试

首次运行前完成上述开发依赖安装。只需启动开发数据库和 Redis，浏览器测试会构建并启动一套临时站点。

```sh
(cd frontend && npx playwright install --with-deps chromium --only-shell)
npm --prefix frontend run format:check
npm --prefix frontend run typecheck
npm --prefix frontend test
(cd backend && go vet -tags=nomsgpack ./...)
./scripts/test-api.sh -race
./scripts/test-e2e.sh
```

前端执行 `npm --prefix frontend run format` 可统一 Vue、TypeScript 和样式文件格式。接口生成文件由 OpenAPI 工具维护。

Go 测试使用独立 PostgreSQL schema，覆盖会话、文章权限、附件、版本冲突、压缩包处理和社区管理。并发检测需要本机有 C 编译器。浏览器测试使用随机项目名、端口和临时卷，验证图文往返、跨账号授权与撤销、草稿冲突、讨论和视频转码。测试完成后脚本只清理本次创建的测试环境。

`./scripts/test-e2e.sh --s3` 使用仅在测试网络内可见的临时 MinIO 和私有桶，运行相同的测试。也可附加 Playwright 参数，例如 `./scripts/test-e2e.sh --grep ZIP`。
