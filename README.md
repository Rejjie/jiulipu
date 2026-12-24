# 就离谱（jiulipu）

摇出 10 个互不重复的数字，点「就离谱」，得到一段必须以这串数字为主角的荒诞小故事。

- 前端 `apps/web`：Vite + React + TypeScript + Tailwind，结果卡片用 `html-to-image` 前端出图
- 后端 `apps/api`：Go 1.23 + Gin + GORM + MySQL 8 + Redis 7，`net/http` 流式调用 DeepSeek（`stream=true`），SSE 回推前端
- 规格文档 `docs/`：产品边界、接口契约、提示词规格、数据库结构

## 目录结构

```
jiulipu/
├── apps/
│   ├── api/              # Go 后端：配额、SSE 生成、历史、分享
│   └── web/              # React 前端：首页摇号/流式故事、结果卡片、历史页、分享页
├── docs/
│   ├── SPEC.md           # 产品规格：边界、交互、固定 10 位数字、限额
│   ├── API_CONTRACT.md   # 接口契约：8 个端点与 SSE 事件、错误码
│   ├── PROMPT_SPEC.md    # 提示词规格 v4：酒后胡编引擎、参数、正文校验规则
│   └── SCHEMA.sql        # 建表语句：devices、generations、daily_usage
├── deploy/prod/          # 生产部署：deploy.sh / rollback.sh / deploy-web.sh / compose / Nginx
├── ops.sh                # 运维统一入口（prod / rollback / web / status / logs）
├── .env.example          # 环境变量样例
├── AGENT-PROMPT.md       # 编码 Agent 工作规则
└── README.md
```

## 环境变量

| 变量 | 必填 | 说明 |
| --- | --- | --- |
| `DEEPSEEK_API_KEY` | 生产必填 | 仅后端持有；留空时使用 mock provider |
| `DEEPSEEK_BASE_URL` | 否 | DeepSeek 接口地址，默认 `https://api.deepseek.com` |
| `DEEPSEEK_MODEL` | 否 | 模型标识，默认 `deepseek-flash`（DeepSeek-V4.1-Flash） |
| `MOCK_STORY_DROP_DIGITS` | 否 | mock 生成时故意漏数字，仅用于验证“失败不扣次数” |
| `MYSQL_DSN` | 是 | MySQL 连接串，MySQL 是唯一真相源 |
| `REDIS_URL` | 是 | Redis 连接串，仅用于配额预占、限流、生成锁、quota 短缓存 |
| `DAILY_LIMIT` | 否 | 每设备每日免费次数，默认 5 |
| `RATE_LIMIT_PER_MINUTE` | 否 | 每分钟每 IP / 每设备请求上限，默认 60，超限 429 |
| `CORS_ORIGIN` | 是 | 允许的前端来源，逗号分隔；本地联调需含 `http://localhost:17651` |
| `VITE_API_BASE` | 否 | 前端专用（`apps/web/.env`），后端地址，默认 `http://localhost:19765` |

复制样例文件后填写：`cp .env.example .env`。

## 本地启动

依赖：Go 1.23+、MySQL 8.0+（本机实测 9.6.0）、Redis 7+。

```bash
# 1) 建库：应用只建表不建库，库需先建好
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS jiulipu CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"

# 2) 准备环境变量：.env 不参与版本管理
cp .env.example .env    # 填写 MYSQL_DSN / REDIS_URL / CORS_ORIGIN
set -a; source .env; set +a

# 3) 构建与启动
cd apps/api
go mod tidy && go build ./... && go test ./...

# AUTO_MIGRATE=true 时启动执行 migrations/000001_init.up.sql（CREATE TABLE IF NOT EXISTS，可重复执行）
AUTO_MIGRATE=true go run ./cmd/server
```

自检：

```bash
curl http://localhost:19765/health
curl "http://localhost:19765/api/quota?deviceKey=test"
```

- 端口默认 `19765`，可用 `PORT` 覆盖；`GIN_MODE` 未设置时默认 `release`，本地要看路由表用 `GIN_MODE=debug`。
- Redis 不可用时服务仍会启动，`/health` 中 `redis` 字段为 `down`、`status` 为 `degraded`，配额查询回源 MySQL。
- `MYSQL_DSN` 缺失时服务直接启动失败，不做降级。

## 前端启动

```bash
pnpm install                      # 仓库根目录，pnpm workspace
pnpm --filter web dev             # http://localhost:17651
pnpm --filter web build           # tsc --noEmit && vite build
```

- 后端地址默认 `http://localhost:19765`，需要改时在 `apps/web/.env` 写 `VITE_API_BASE`。
- 后端 `CORS_ORIGIN` 必须包含 `http://localhost:17651`，否则浏览器会拦掉所有请求。
- 设备 ID 首次进入生成并存 `localStorage`（key：`jiulipu.deviceKey`，UUID v4），刷新不变。
- 页内路由走 hash：`#/`（首页）、`#/history`（历史）、`#/s/<shareId>`（分享页）。
- 结果卡片用 `html-to-image` 在浏览器里导出 1080×1440 PNG，服务端不渲染、不存储图片。

## 部署（自有 VPS + 域名）

部署统一由 `./ops.sh` 驱动，细节见 [deploy/prod/DEPLOY.md](deploy/prod/DEPLOY.md)。架构：宿主机 Nginx（SSL + 前端静态站点，域名 `jiulipu.1fish.cc`）→ API 容器 `127.0.0.1:19765`；MySQL / Redis 用宿主机或托管实例。

```bash
# 首次（可选：全新 VPS 先跑 deploy/prod/init-server.sh）
cp deploy/prod/.env.production.example deploy/prod/.env.production   # 填 MYSQL_DSN / REDIS_URL / DEEPSEEK_API_KEY
sudo EMAIL=you@example.com bash deploy/prod/certbot.sh                # 签发证书，自动切换 HTTP → HTTPS 配置
./ops.sh prod --with-web
```

| 命令 | 说明 |
| --- | --- |
| `./ops.sh prod` | 备份镜像 → git pull → 构建 → 重启 → 健康检查（失败自动回滚） |
| `./ops.sh prod --no-pull` | 跳过 git pull |
| `./ops.sh prod --no-cache` | 全量重建镜像 |
| `./ops.sh prod --with-web` | 后端部署后顺带构建发布前端 |
| `./ops.sh web --no-build` | 只同步已有 `apps/web/dist` |
| `./ops.sh status` / `./ops.sh logs api` | 容器状态 / JSON 日志 |
| `./ops.sh rollback` | 回滚到上一个成功部署的镜像 |
| `sudo bash deploy/prod/certbot.sh --renew` | 手动续期证书（certbot 自带 systemd timer，通常无需手动） |

- 迁移：`.env.production` 首次保持 `AUTO_MIGRATE=true`，启动时执行内嵌建表脚本（可重复执行）；稳定后改为 `false`，改用 `mysql -u... jiulipu < docs/SCHEMA.sql`。
- 前端同源发布：`VITE_API_BASE` 留空时前端请求 `/api`，由 Nginx 反代到后端；`CORS_ORIGIN` 仍需填最终域名。
- Nginx 的 `/api/` 必须 `proxy_buffering off`，否则 SSE 故事流会被攒到最后一次性返回。
- 上线自检：`curl https://<域名>/health`；连续请求超过 `RATE_LIMIT_PER_MINUTE` 次应返回 429。


## 阶段进度

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| 0 | 仓库骨架与四份规格文档 | 已完成 |
| 1 | 后端骨架：配置、DB/Redis 连接、`/health`、`/api/quota` | 已完成 |
| 2 | 配额：Redis Lua 预占与失败回滚 | 已完成 |
| 3 | 提示词拼装与 DeepSeek 流式生成、`/api/story/stream` SSE | 已完成 |
| 4 | 历史与分享：`/api/history`、`/api/story/:id`、`/api/share` | 已完成 |
| 5 | 前端首页：三档数字生成、摇号交互、流式故事渲染 | 已完成 |
| 6 | 结果卡片与历史页：`html-to-image` 出图、保存 PNG、累计统计、分享页 | 已完成 |
| 7 | 联调、E2E 验收、限额与失败不扣次数验证 | 待开始 |
| 8 | 上线前收口：限流、提示词负面约束、JSON 日志、埋点、容器化部署 | 已完成 |

## 文档

- 产品口径以 [docs/SPEC.md](docs/SPEC.md) 为唯一准绳
- 前后端联调以 [docs/API_CONTRACT.md](docs/API_CONTRACT.md) 为准
- 提示词与验收阈值见 [docs/PROMPT_SPEC.md](docs/PROMPT_SPEC.md)
- 表结构见 [docs/SCHEMA.sql](docs/SCHEMA.sql)
