#!/usr/bin/env bash
# ============================================================
# 就离谱 VPS 初始化脚本
# ============================================================
# 适用：Ubuntu 22.04 / 24.04（root），已有或即将安装 MySQL / Redis
# 用法：
#   DOMAIN=jiulipu.1fish.cc bash deploy/prod/init-server.sh
# ============================================================
set -euo pipefail

DOMAIN="${DOMAIN:-jiulipu.1fish.cc}"

GREEN='\033[0;32m'; RED='\033[0;31m'; NC='\033[0m'
info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

[[ "$(id -u)" -eq 0 ]] || error "请以 root 用户执行"

info "更新系统包..."
apt-get update -y && apt-get upgrade -y

info "安装基础工具..."
apt-get install -y curl git nginx certbot python3-certbot-nginx rsync

if command -v docker >/dev/null 2>&1; then
    info "Docker 已安装: $(docker --version)"
else
    info "安装 Docker..."
    curl -fsSL https://get.docker.com | sh
    systemctl enable docker
    systemctl start docker
fi

info "准备静态站点目录与证书目录..."
mkdir -p /var/www/jiulipu /var/www/certbot

cat <<EOF

初始化完成。后续步骤：
  1. 安装并配置 MySQL / Redis（并在 MySQL 建库 jiulipu）
  2. cp deploy/prod/.env.production.example deploy/prod/.env.production，填入真实配置
  3. 签发证书：sudo EMAIL=you@example.com bash deploy/prod/certbot.sh
  4. 部署：./ops.sh prod --with-web
EOF
