# 就离谱 部署运维指南（自有 VPS + 域名）

> 统一入口：`./ops.sh`。MySQL / Redis 跑在宿主机或托管实例，前后端都跑在 Docker 镜像里，宿主机 Nginx 只做 TLS 终结与反向代理。

## 架构

```
用户 https://jiulipu.1fish.cc
        │
        ▼
宿主机 Nginx（SSL 终结 / 反向代理 / Gzip）
        ├─ /            → 127.0.0.1:18080（web 容器：静态资源 + SPA 回退）
        ├─ /api/        → 127.0.0.1:19765（SSE：proxy_buffering off）
        └─ /health      → 127.0.0.1:19765/health
                │
                ▼
        API 容器 jiulipu-api（Docker，仅回环端口）
                ├─ MySQL: host.docker.internal:3306
                └─ Redis: host.docker.internal:6379
```

- 容器内 `127.0.0.1` 指向容器自身，必须用 `host.docker.internal`（compose 的 `extra_hosts` 已配置）。
- 两个容器都只绑定 `127.0.0.1`，不直接暴露公网。
- 宿主机不再存放任何前端静态文件，`/var/www` 只保留 certbot 校验目录。

## 目录

```
ops.sh                          # 统一入口
deploy/prod/
├── deploy.sh                   # 备份镜像（api + web）→ git pull → 构建 → 重启 → 健康检查 → 回滚
├── rollback.sh                 # api 与 web 成对回滚到上一次备份镜像
├── certbot.sh                  # 首次签发 / 续期证书（自动切换 HTTP → HTTPS 配置）
├── docker-compose.prod.yml     # api、web 两个服务定义
├── .env.production.example     # 生产环境变量模板
├── nginx/jiulipu.conf          # 宿主机 Nginx 配置（HTTPS，域名 jiulipu.1fish.cc）
├── nginx/jiulipu-http.conf     # 仅 HTTP 配置（供 certbot 首次校验）
└── init-server.sh              # 全新 VPS 初始化
```

## 首次部署

```bash
# 0) 全新 VPS（可选，默认域名 jiulipu.1fish.cc）
sudo bash deploy/prod/init-server.sh

# 1) 建库（应用只建表不建库）
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS jiulipu CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"

# 2) 生产环境变量
cp deploy/prod/.env.production.example deploy/prod/.env.production
vi deploy/prod/.env.production     # MYSQL_DSN / REDIS_URL / DEEPSEEK_API_KEY / CORS_ORIGIN

# 3) 签发证书（自动安装 HTTP 配置 → webroot 校验 → 切换 HTTPS 配置并重载 Nginx）
sudo EMAIL=you@example.com bash deploy/prod/certbot.sh

# 4) 部署（api + web 两个镜像一起构建并重启）
./ops.sh prod
```

首次部署时 `.env.production` 保持 `AUTO_MIGRATE=true`，容器启动会执行内嵌建表脚本（可重复执行）。稳定后改为 `false`，改用 `mysql -u... jiulipu < docs/SCHEMA.sql` 手动迁移。

## 日常操作

| 命令 | 说明 |
| --- | --- |
| `./ops.sh prod` | 拉代码 → 构建（api + web）→ 重启 → 健康检查 |
| `./ops.sh prod --no-pull` | 跳过 git pull（本机/已手动更新代码） |
| `./ops.sh prod --no-cache` | 全量重建镜像 |
| `./ops.sh status` | 查看容器状态 |
| `./ops.sh logs api` | 跟踪 API 日志（JSON） |
| `./ops.sh rollback` | api 与 web 成对回滚到上一个成功部署的镜像 |
| `sudo bash deploy/prod/certbot.sh --renew` | 手动续期证书（certbot 自带 systemd timer） |

`deploy.sh` 失败策略：构建失败直接退出、不动线上；健康检查失败自动调用 `rollback.sh`。

## 校验

```bash
curl -s http://127.0.0.1:19765/health        # 容器侧
curl -s https://jiulipu.1fish.cc/health  # 经 Nginx
# 连续请求超过 RATE_LIMIT_PER_MINUTE 次应返回 429
```

## 常见问题

1. **容器连不上宿主机 MySQL**：确认 `.env.production` 用 `host.docker.internal`；Linux 上由 compose 的 `extra_hosts: host-gateway` 提供解析。
2. **故事流没有增量、最后一次性出现**：Nginx 缺少 `proxy_buffering off`，对照 `nginx/jiulipu.conf`。
3. **所有请求都被限流成同一个 IP**：Nginx 必须透传 `X-Forwarded-For`，缺失时限流退化按单一 IP 计数。
4. **日志里没有故事正文**：符合预期；生成链路只记录 `generationId/digitCount/latencyMs/coverage/status`。
5. **回滚提示无备份**：只有部署过且健康检查通过的实例才会写入 `deploy/prod/.rollback/latest.txt`。
6. **前端接口 404 / 页面没更新**：确认宿主机 Nginx 的 `location /` 指向 `127.0.0.1:18080`（web 容器），而不是某个静态目录；改完仓库配置需 `./ops.sh prod --sync-nginx` 或手动 `cp + nginx -t + reload` 才生效。
