# 部署文档（前后端容器分离）

本文档记录就离谱（jiulipu）的生产部署方式，以及 2026-12-28 在本地完成的一次完整部署预演结果。
所有命令均在仓库根目录 `/Users/fengrenjie/Documents/jiulipu` 下执行。

## 一、架构

```
浏览器
  │
  ├─ :80/:443 ── 宿主机 Nginx（可选，SSL 终结 / 域名）
  │                  │
  │                  └─► 127.0.0.1:18080 ── jiulipu-web 容器（nginx:alpine）
  │                                             ├─ /        静态资源（Vite 构建产物）
  │                                             └─ /api/    反向代理 ──┐
  │                                                                    │
  └─ 127.0.0.1:19765 ── jiulipu-api 容器（distroless，Go 静态二进制）◄─┘
                             │
                             ├─► host.docker.internal:3306  MySQL（宿主机）
                             └─► host.docker.internal:6379  Redis（宿主机）
```

要点：

- **前后端两个独立镜像、两个独立容器**：`jiulipu-api` 与 `jiulipu-web`，各自可单独重建、单独回滚。
- **前端同源**：`VITE_API_BASE` 留空，前端请求 `/api/*`，由 web 容器的 nginx 反代到 `api:19765`（容器网络内解析服务名）。
- **SSE 必须关缓冲**：`/api/` 段配置了 `proxy_buffering off` 与 `proxy_read_timeout 300s`，否则流式故事会被整段缓存后一次性吐出。
- **数据库与 Redis 不在容器内**：容器通过 `host.docker.internal` 访问宿主机服务，compose 里已声明 `extra_hosts: host.docker.internal:host-gateway`（Linux 必需）。
- **端口只绑回环**：两个容器均只映射到 `127.0.0.1`，对外统一由宿主机 Nginx 或内网代理暴露，避免直接公网可达。

## 二、目录与文件

| 路径 | 作用 |
| --- | --- |
| `ops.sh` | 运维统一入口：`prod` / `rollback` / `status` / `logs` |
| `Dockerfile` | 后端多阶段构建（golang:1.23-alpine → distroless），产出 `jiulipu-api:latest` |
| `apps/web/Dockerfile` | 前端多阶段构建（node:20-alpine + pnpm → nginx:1.27-alpine），产出 `jiulipu-web:latest` |
| `apps/web/nginx.conf` | web 容器内 nginx 配置：SPA 回退、`/api/` 反代、静态资源缓存 |
| `deploy/prod/docker-compose.prod.yml` | 定义 `api`、`web` 两个服务 |
| `deploy/prod/.env.production` | 生产环境变量（已被 `.gitignore` 忽略，需从 example 复制） |
| `deploy/prod/deploy.sh` | 部署主流程：备份（api + web）→ 构建 → 重启 → 健康检查 → 清理，失败自动回滚 |
| `deploy/prod/rollback.sh` | api 与 web 成对回滚到上一次成功部署的镜像 |
| `deploy/prod/init-server.sh` | 新机器初始化（Docker、Nginx、证书目录等） |
| `deploy/prod/nginx/` | 宿主机 Nginx 配置（HTTP / HTTPS 两套） |

## 三、环境准备

### 1. 依赖

- Docker ≥ 24，且带 `docker compose` 插件（预演环境为 Docker 29.2.1 / Compose v5.1.0）
- 宿主 MySQL 8 与 Redis 6+（本机：`127.0.0.1:3306` root 空密码、`127.0.0.1:6379`）
- 可用磁盘 ≥ 3 GB（两个镜像合计约 200 MB，构建缓存另计）

### 2. 环境变量

```bash
cp deploy/prod/.env.production.example deploy/prod/.env.production
```

需要改的字段：

| 变量 | 说明 |
| --- | --- |
| `MYSQL_DSN` | 必须用 `host.docker.internal`，不能用 `127.0.0.1`（容器内的回环是容器自己） |
| `REDIS_URL` | 同上 |
| `DEEPSEEK_API_KEY` | 留空则自动走 mock provider，线上务必填真实值 |
| `CORS_ORIGIN` | 与最终访问来源一致（同源部署时可填站点域名） |
| `AUTO_MIGRATE` | 首次部署保持 `true`，会执行内嵌建表脚本且可重复执行 |

本机预演用的是：`MYSQL_DSN=root:@tcp(host.docker.internal:3306)/jiulipu?...`、`CORS_ORIGIN=http://localhost:18080`、真实 DeepSeek key。

### 3. 前置冲突检查

本机若已用 tmux 跑着 `:19765` 的裸二进制，必须先停掉，否则端口占用导致容器起不来：

```bash
tmux kill-session -t jiulipu-api 2>/dev/null
lsof -ti:19765 | xargs kill -9 2>/dev/null
```

## 四、部署

```bash
# 本地预演（不拉代码，全量重建）
./ops.sh prod --no-pull --no-cache

# 生产（拉取最新 main 后构建）
./ops.sh prod
```

前后端都是镜像，`ops.sh prod` 一次把 `jiulipu-api`、`jiulipu-web` 都构建并重启，没有单独发布前端的步骤。

`deploy.sh` 的执行顺序：

1. 备份当前 api / web 镜像 tag 到 `deploy/prod/.rollback/`
2. `git pull`（`--no-pull` 跳过）
3. 构建 `jiulipu-api`、`jiulipu-web` 两个镜像
4. `docker compose up -d` 重启容器
5. 健康检查 `http://127.0.0.1:19765/health`（最长 90 秒，可用 `HEALTH_URL`、`HEALTH_TIMEOUT` 覆盖）
6. 成功则清理悬空镜像；失败自动回滚到备份镜像

成功输出示例：

```
 Image jiulipu-api:latest Built
 Image jiulipu-web:latest Built
━━━ Step 5: 健康检查（最长 90s） ━━━
 健康检查通过 ✓ (http://127.0.0.1:19765/health)
 部署成功 ✓
```

## 五、验证

```bash
# 容器状态
./ops.sh status

# 容器日志
./ops.sh logs api
./ops.sh logs web

# 前端页面
curl -o /dev/null -w "%{http_code}\n" http://127.0.0.1:18080/

# 后端健康检查（容器内）
curl -s http://127.0.0.1:19765/health

# 端到端流式生成（经 web 容器反代，验证 SSE + MySQL + Redis + DeepSeek 全链路）
curl -N -X POST http://127.0.0.1:18080/api/story/stream \
  -H 'Content-Type: application/json' \
  -H "X-Device-Id: $(uuidgen)" \
  -d '{"numbers":[62,47,83,9,35,21,118]}'
```

预演实测结果：

| 检查项 | 结果 |
| --- | --- |
| `jiulipu-api` / `jiulipu-web` 容器 | 均为 Up |
| `http://127.0.0.1:18080/` | 200，返回前端 HTML |
| `http://127.0.0.1:19765/health` | 健康检查通过 |
| 经 web 容器反代的故事生成 | `done` 事件正常，正文 187 字，SSE 未被缓冲 |
| 生成记录落库 | 正常（历史页可查，含完整正文） |

## 六、生产首次部署

```bash
# 1. 新机器初始化（Docker / Nginx / 目录）
sudo bash deploy/prod/init-server.sh

# 2. 拉代码并配置环境变量
git clone <repo> && cd jiulipu
cp deploy/prod/.env.production.example deploy/prod/.env.production
vim deploy/prod/.env.production

# 3. 首次部署（含建表）
./ops.sh prod

# 4. 配置宿主机 Nginx（HTTP 先跑通，再签证书）
sudo cp deploy/prod/nginx/jiulipu-http.conf /etc/nginx/conf.d/jiulipu.conf
sudo nginx -t && sudo systemctl reload nginx

# 5. 签发证书后切 HTTPS
sudo bash deploy/prod/certbot.sh
```

注意：宿主机 Nginx 的 `location /` 必须反代到 `127.0.0.1:18080`（web 容器），宿主机上不再存放前端静态文件；`/api/` 可直连 `127.0.0.1:19765` 少一跳。仓库里的 `nginx/jiulipu.conf` 已按此配置，改完需 `./ops.sh prod --sync-nginx` 或手动 `cp + nginx -t + reload` 才会在服务器上生效。

## 七、回滚

```bash
./ops.sh rollback            # api 与 web 成对回滚到上一次成功部署的镜像
./ops.sh status              # 确认容器状态
HEALTH_URL=http://127.0.0.1:19765/health ./ops.sh rollback   # 指定健康检查地址
```

镜像备份位于 `deploy/prod/.rollback/`（api / web 共用同一个 `backup-YYYYmmddHHMMSS` 标签），Nginx 配置备份同目录（`nginx-YYYYmmddHHMMSS.conf`）。只回滚到存在的镜像，某一个缺失时跳过并告警，避免半回滚。

## 八、常见问题

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 构建报 `"/apps/web/nginx.conf": not found` | `.dockerignore` 把 `apps/web` 排除了 | 已在仓库中修正，保留 `apps/web`、排除 `**/node_modules` 与 `**/dist` |
| `ERR_PNPM_IGNORED_BUILDS: esbuild` | pnpm 10 默认禁止依赖执行构建脚本 | 镜像内改为 `pnpm install --allow-build=esbuild` |
| 容器起来了但接口 500 / 连不上库 | DSN 写了 `127.0.0.1` | 改为 `host.docker.internal`，并确认 compose 里有 `extra_hosts` |
| 故事一次性蹦出来，没有逐字 | nginx 缓冲了 SSE | 确认 `/api/` 段有 `proxy_buffering off`、`proxy_read_timeout 300s` |
| `bind: address already in use` | 本机裸二进制占用 `19765` | 先 `lsof -ti:19765 | xargs kill -9` |
| 前端请求 404 | web 容器没有 `/api` 反代或被宿主机 Nginx 覆盖 | 检查 `apps/web/nginx.conf` 与宿主机 Nginx 的 upstream 指向 |

## 九、日常运维

```bash
./ops.sh status           # 容器状态
./ops.sh logs api         # 跟踪 API 日志（-f --tail=100）
./ops.sh logs web         # 跟踪 web 日志
./ops.sh prod             # 发布新版本（自动备份 + 健康检查 + 失败回滚）
./ops.sh rollback         # 出问题时回滚
```

镜像与容器命名固定：`jiulipu-api`、`jiulipu-web`，compose 项目名 `jiulipu`（见 compose 顶层 `name:`，避免与同机其它项目重名）。

## 十、境内访问：Cloudflare 免费代理

### 1. 先判断是不是 IP/路由问题

在境内网络（不开代理）执行：

```bash
nc -vz jiulipu.1fish.cc 443
curl -v --max-time 10 https://jiulipu.1fish.cc/health 2>&1 | head -20
traceroute -n -m 20 -w 2 89.117.17.164
```

- 卡在 `Trying <ip>:443...` → TCP 层不通（IP 级封锁或路由丢包）
- 能 `Connected` 但 TLS 握手断开 → SNI 拦截
- `traceroute` 在 `202.97.x.x`（电信国际出口）之后全是 `*` → **国际路由丢包**

2026-12 本机实测结论：`89.117.17.164`（Contabo 美西）在电信 → Cogent 段静默丢包，
表现为境内直连 22/80/443 全部超时。此类问题**换 IP、换端口都无效**，只能改变路径。

### 2. 可选路径

| 方案 | 成本 | 是否动 `mioface` | 说明 |
| --- | --- | --- | --- |
| Cloudflare 免费代理 | 0 | 需整域迁 NS | 推荐；绕开 Cogent 段 |
| 香港/日本轻量机反代 | ¥24~40/月 | 不动 | 只改 `jiulipu` 的 A 记录 |
| 换 IP / 换端口 | 免费但无效 | — | 同机房同路由，不要浪费时间 |
| 国内服务器 + 备案 | ¥24~99/月 | 不动 | 体验最好，备案需 1~3 周 |

### 3. Cloudflare 接入步骤

1. **导出记录**：GoDaddy → DNS，逐页截图或导出；`dig` 交叉核对 A / CNAME / MX / TXT。
2. **CF 建站**：Add site → `1fish.cc` → Free，记录全部先设**灰云**；
   `@`、`api`、`mioface`、`data` 原样保留，`jiulipu` 建议由 CNAME 改为 A（值 `89.117.17.164`）。
   注意：**不要把 NS 记录导入 CF**；邮件相关（MX、`email`、`autodiscover`、`lyncdiscover`、SPF/DKIM）必须灰云。
3. **GoDaddy 改 NS**：Nameservers → 自定义 → 填 CF 的两个 NS。
   前置：关闭 DNSSEC、关闭 Domain Forwarding、必要时临时关闭 Domain Protection。
4. **等 Active** 并验证其它站点：

   ```bash
   dig +short NS 1fish.cc @8.8.8.8
   curl -sI https://mioface.1fish.cc/ | head -1
   ```

5. **只给 `jiulipu` 开橙云**，SSL/TLS 设为 **Full (strict)**，关闭 Rocket Loader，
   为 `jiulipu.1fish.cc/api/*` 加 Page Rule（Cache Level: Bypass）。
6. **关 VPN 实测**：

   ```bash
   dig +short jiulipu.1fish.cc                       # 应为 CF 段 104.x / 172.x
   curl -sI https://jiulipu.1fish.cc/health | grep -i cf-ray
   ```

### 4. 源站已内置的配套改动

| 文件 | 作用 |
| --- | --- |
| `deploy/prod/nginx/cloudflare-realip.conf` | 按 CF 官方网段还原 `CF-Connecting-IP`，否则限流会把全站当成一个 IP |
| `deploy/prod/nginx/jiulipu.conf`（443 块） | `include` 上述 snippet；并补 `/.well-known/acme-challenge/`，防止 CF 开 Always Use HTTPS 后证书续期失败 |

安装到宿主机：

```bash
sudo ./ops.sh prod --sync-nginx     # 会同时同步 conf 与 snippet，失败自动回滚
```

### 5. 局限

- CF 免费线路境内速度不保证，首次打开 1~3 秒属正常；不建议使用第三方“优选 IP”。
- CF 对无响应连接有 100 秒上限（524）；本项目首 token 超时为 30 秒，正好规避。
- 整域迁 NS 会影响同域其它站点，务必先灰云验证 `mioface` 正常后再开橙云。

