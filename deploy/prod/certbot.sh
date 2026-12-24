#!/usr/bin/env bash
# ============================================================
# 就离谱 证书签发 / 续期脚本（Let's Encrypt + certbot webroot）
# ============================================================
# 首次签发：先挂 HTTP 配置 → webroot 校验 → 自动切换 HTTPS 配置并重载 Nginx
#
# 用法：
#   sudo EMAIL=you@example.com bash deploy/prod/certbot.sh
#   sudo bash deploy/prod/certbot.sh --renew            # 续期（可放 crontab）
#   sudo EMAIL=you@example.com bash deploy/prod/certbot.sh --staging   # 演练，签测试证书
#
# 环境变量：
#   DOMAIN          默认 jiulipu.1fish.cc
#   EMAIL           首次签发必填（证书到期通知）
#   WEBROOT         默认 /var/www/certbot
#   NGINX_CONF_DST  默认 /etc/nginx/conf.d/jiulipu.conf
# ============================================================
set -euo pipefail

DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"
NGINX_SRC_DIR="$DEPLOY_DIR/nginx"
HTTP_CONF_SRC="$NGINX_SRC_DIR/jiulipu-http.conf"
HTTPS_CONF_SRC="$NGINX_SRC_DIR/jiulipu.conf"
BACKUP_DIR="$DEPLOY_DIR/.rollback"

DOMAIN="${DOMAIN:-jiulipu.1fish.cc}"
EMAIL="${EMAIL:-}"
WEBROOT="${WEBROOT:-/var/www/certbot}"
NGINX_CONF_DST="${NGINX_CONF_DST:-/etc/nginx/conf.d/jiulipu.conf}"

GREEN='\033[0;32m'; YELLOW='\033[1;33m'; RED='\033[0;31m'; NC='\033[0m'
info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

usage() {
    sed -n '5,17p' "$0" | sed 's/^# \{0,1\}//'
}

MODE="issue"
STAGING=0
for arg in "$@"; do
    case "$arg" in
        --renew) MODE="renew" ;;
        --staging) STAGING=1 ;;
        --help|-h) usage; exit 0 ;;
        *) error "未知参数: ${arg}（可用: --renew / --staging / --help）" ;;
    esac
done

[[ "$(id -u)" -eq 0 ]] || error "请以 root 执行（sudo）"
command -v nginx >/dev/null 2>&1 || error "Nginx 未安装"

reload_nginx() {
    nginx -t || error "nginx -t 校验失败，请检查配置"
    systemctl reload nginx || error "Nginx 重载失败"
}

# 续期模式：证书已存在，只续期并重载
if [[ "$MODE" == "renew" ]]; then
    command -v certbot >/dev/null 2>&1 || error "certbot 未安装"
    info "续期证书: $DOMAIN"
    certbot renew --cert-name "$DOMAIN" --quiet
    reload_nginx
    info "续期完成并已重载 Nginx"
    exit 0
fi

# ----- 首次签发前置 -----
[[ -f "$HTTP_CONF_SRC" ]] || error "缺少 $HTTP_CONF_SRC"
[[ -f "$HTTPS_CONF_SRC" ]] || error "缺少 $HTTPS_CONF_SRC"
[[ -n "$EMAIL" ]] || error "请用 EMAIL=you@example.com 指定证书通知邮箱"

if ! command -v certbot >/dev/null 2>&1; then
    info "安装 certbot..."
    apt-get update -y
    apt-get install -y certbot
fi

mkdir -p "$WEBROOT" "$BACKUP_DIR"

# ----- 1. 上 HTTP 配置（避免引用不存在的证书导致 nginx -t 失败）-----
if [[ -f "$NGINX_CONF_DST" ]]; then
    BACKUP_CONF="$BACKUP_DIR/nginx-$(date +%Y%m%d%H%M%S).conf"
    cp "$NGINX_CONF_DST" "$BACKUP_CONF"
    info "已备份现有 Nginx 配置: $BACKUP_CONF"
else
    BACKUP_CONF=""
fi

info "安装 HTTP 配置用于 ACME 校验"
cp "$HTTP_CONF_SRC" "$NGINX_CONF_DST"
reload_nginx

# ----- 2. 申请证书 -----
CERT_ARGS=(certonly --webroot -w "$WEBROOT" -d "$DOMAIN"
    --email "$EMAIL" --agree-tos --non-interactive --keep-until-expiring)
if [[ "$STAGING" == 1 ]]; then
    CERT_ARGS+=(--staging)
    warn "使用 Let's Encrypt Staging 环境，签出的证书不被浏览器信任"
fi

if ! certbot "${CERT_ARGS[@]}"; then
    warn "证书签发失败，Nginx 当前为 HTTP 配置（站点暂不提供内容）"
    warn "常见原因：域名未解析到本机、80 端口未放行、WEBROOT 不可写"
    error "请修复后重新执行本脚本"
fi

# ----- 3. 切换 HTTPS 配置 -----
info "安装 HTTPS 配置"
cp "$HTTPS_CONF_SRC" "$NGINX_CONF_DST"

if ! nginx -t; then
    warn "HTTPS 配置校验失败，回滚 Nginx 配置"
    if [[ -n "$BACKUP_CONF" && -f "$BACKUP_CONF" ]]; then
        cp "$BACKUP_CONF" "$NGINX_CONF_DST"
        nginx -t && systemctl reload nginx || true
    fi
    error "请检查 $HTTPS_CONF_SRC 中的证书路径与 $DOMAIN 是否一致"
fi
systemctl reload nginx || error "Nginx 重载失败"

# ----- 4. 输出结果 -----
info "证书签发完成 ✓"
certbot certificates --cert-name "$DOMAIN" 2>/dev/null | sed -n '/Certificate Name/,/Path/p' || true
echo ""
info "续期：证书包自带 systemd timer（systemctl list-timers | grep certbot）；"
info "也可用 crontab 兜底：0 3 * * * bash $DEPLOY_DIR/certbot.sh --renew"
info "自检：curl -sI https://$DOMAIN/health | head -1"
