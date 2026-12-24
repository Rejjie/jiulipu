#!/usr/bin/env bash
# ============================================================
# 就离谱 生产部署脚本（自有 VPS + 域名）
# ============================================================
# 流程：备份当前镜像 → git pull → 构建镜像 → 重启容器
#       → 健康检查 → 清理悬空镜像；健康检查失败自动回滚
#
# 用法：
#   ./ops.sh prod                # 正常部署
#   ./ops.sh prod --no-pull      # 跳过 git pull（本机验证）
#   ./ops.sh prod --no-cache     # 全量重建镜像
#   ./ops.sh prod --with-web     # 后端部署后顺带发布前端
#   ./ops.sh prod --sync-nginx   # 同步仓库 Nginx 配置（会先备份并 nginx -t）
# ============================================================
set -euo pipefail

DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$DEPLOY_DIR/../.." && pwd)"
COMPOSE_FILE="$DEPLOY_DIR/docker-compose.prod.yml"
ENV_FILE="$DEPLOY_DIR/.env.production"
BACKUP_DIR="$DEPLOY_DIR/.rollback"
IMAGE_NAME="jiulipu-api"
CONTAINER_NAME="jiulipu-api"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:19765/health}"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-90}"
NGINX_CONF_SRC="$DEPLOY_DIR/nginx/jiulipu.conf"
NGINX_CONF_DST="${NGINX_CONF_DST:-/etc/nginx/conf.d/jiulipu.conf}"

RED='\033[0;31m'; GREEN='\033[0;32m'; YELLOW='\033[1;33m'; CYAN='\033[0;36m'; BOLD='\033[1m'; NC='\033[0m'
info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }
step()  { echo -e "\n${BOLD}━━━ $* ━━━${NC}"; }

usage() {
    sed -n '5,13p' "$0" | sed 's/^# \{0,1\}//'
}

# ----- 参数 -----
PULL_GIT=1
BUILD_NO_CACHE=0
WITH_WEB=0
SYNC_NGINX=0
for arg in "$@"; do
    case "$arg" in
        --no-pull) PULL_GIT=0 ;;
        --no-cache) BUILD_NO_CACHE=1 ;;
        --with-web) WITH_WEB=1 ;;
        --sync-nginx) SYNC_NGINX=1 ;;
        --help|-h) usage; exit 0 ;;
        *) error "未知参数: ${arg}（可用: --no-pull / --no-cache / --with-web / --sync-nginx）" ;;
    esac
done

# ----- 前置检查 -----
[[ -f "$ENV_FILE" ]] || error "缺少 ${ENV_FILE}，请先执行: cp $DEPLOY_DIR/.env.production.example $ENV_FILE 并填写"
[[ -f "$COMPOSE_FILE" ]] || error "缺少 $COMPOSE_FILE"
command -v docker >/dev/null 2>&1 || error "Docker 未安装"
command -v curl >/dev/null 2>&1 || error "curl 未安装，无法做健康检查"

if docker compose version >/dev/null 2>&1; then
    COMPOSE_CMD="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE_CMD="docker-compose"
else
    error "未检测到 Docker Compose，请安装 docker-compose-plugin"
fi
COMPOSE_EXEC="$COMPOSE_CMD -f $COMPOSE_FILE --env-file $ENV_FILE"

info "=========================================="
info "  就离谱 生产部署"
info "  $(date '+%Y-%m-%d %H:%M:%S')"
info "=========================================="

# ----- Step 0: Nginx 配置检查 / 可选同步 -----
step "Step 0: 检查宿主机 Nginx 配置"
sync_nginx_config() {
    mkdir -p "$BACKUP_DIR"
    local backup_conf
    backup_conf="$BACKUP_DIR/nginx-$(date +%Y%m%d%H%M%S).conf"

    if [[ -f "$NGINX_CONF_DST" ]] && ! cp "$NGINX_CONF_DST" "$backup_conf"; then
        error "备份现有 Nginx 配置失败"
    fi
    cp "$NGINX_CONF_SRC" "$NGINX_CONF_DST" || error "同步 Nginx 配置失败"

    if ! nginx -t; then
        warn "nginx -t 校验失败，回滚 Nginx 配置"
        [[ -f "$backup_conf" ]] && cp "$backup_conf" "$NGINX_CONF_DST"
        error "Nginx 配置未生效，请人工检查 $NGINX_CONF_SRC"
    fi
    systemctl reload nginx || error "Nginx 重载失败"
    info "Nginx 配置已同步并生效"
}

if [[ -f "$NGINX_CONF_SRC" ]]; then
    if [[ ! -f "$NGINX_CONF_DST" ]]; then
        warn "宿主机未安装 Nginx 配置，部署完成后手动执行："
        warn "  cp $NGINX_CONF_SRC $NGINX_CONF_DST && nginx -t && systemctl reload nginx"
    elif ! diff -q "$NGINX_CONF_SRC" "$NGINX_CONF_DST" >/dev/null 2>&1; then
        if [[ "$SYNC_NGINX" == 1 ]]; then
            sync_nginx_config
        else
            warn "仓库与宿主机 Nginx 配置存在差异（加 --sync-nginx 可自动同步）："
            diff "$NGINX_CONF_DST" "$NGINX_CONF_SRC" 2>/dev/null | head -40 || true
        fi
    else
        info "Nginx 配置一致 ✓"
    fi
else
    warn "缺少 ${NGINX_CONF_SRC}，跳过 Nginx 检查"
fi

# ----- Step 1: 备份当前镜像 -----
step "Step 1: 备份当前镜像用于回滚"
mkdir -p "$BACKUP_DIR"
if docker ps --format '{{.Names}}' | grep -qx "$CONTAINER_NAME"; then
    CURRENT_IMAGE_ID="$(docker inspect --format '{{.Image}}' "$CONTAINER_NAME")"
    BACKUP_TAG="backup-$(date +%Y%m%d%H%M%S)"
    docker tag "$CURRENT_IMAGE_ID" "$IMAGE_NAME:$BACKUP_TAG"
    echo "$BACKUP_TAG" > "$BACKUP_DIR/latest.txt"
    info "已备份: $IMAGE_NAME:$BACKUP_TAG"
else
    warn "未检测到运行中的 ${CONTAINER_NAME}，跳过镜像备份"
fi

# ----- Step 2: 拉取代码 -----
if [[ "$PULL_GIT" == 1 ]]; then
    step "Step 2: 拉取最新代码"
    cd "$PROJECT_DIR"
    git fetch origin
    git pull --ff-only || error "git pull 失败（请先处理本地改动）"
    info "代码更新完成: $(git log --oneline -1)"
else
    step "Step 2: 跳过 git pull（--no-pull）"
fi

# ----- Step 3: 构建镜像 -----
step "Step 3: 构建镜像"
export DOCKER_BUILDKIT=1
BUILD_ARGS=(--pull)
if [[ "$BUILD_NO_CACHE" == 1 ]]; then
    BUILD_ARGS+=(--no-cache)
    warn "使用 --no-cache 全量重建，耗时明显变长"
fi
if ! $COMPOSE_EXEC build "${BUILD_ARGS[@]}"; then
    error "镜像构建失败，线上容器未做任何变更"
fi
info "镜像构建完成"

# ----- Step 4: 重启容器 -----
step "Step 4: 重启容器"
$COMPOSE_EXEC up -d --remove-orphans

# ----- Step 5: 健康检查 -----
step "Step 5: 健康检查（最长 ${HEALTH_TIMEOUT}s）"
health_ok() {
    curl -sf --noproxy '*' --max-time 3 "$HEALTH_URL" 2>/dev/null | grep -q '"status":"ok"'
}

elapsed=0
while ! health_ok; do
    if ! docker ps --format '{{.Names}}' | grep -qx "$CONTAINER_NAME"; then
        warn "容器未运行，查看日志：$COMPOSE_EXEC logs --tail=50 api"
        break
    fi
    if [[ "$elapsed" -ge "$HEALTH_TIMEOUT" ]]; then
        break
    fi
    sleep 3
    elapsed=$((elapsed + 3))
done

if ! health_ok; then
    warn "健康检查未通过，开始自动回滚"
    $COMPOSE_EXEC logs --tail=50 api || true
    bash "$DEPLOY_DIR/rollback.sh" || true
    error "本次部署失败，已尝试回滚"
fi
info "健康检查通过 ✓ ($HEALTH_URL)"

# ----- Step 6: 前端（可选）-----
if [[ "$WITH_WEB" == 1 ]]; then
    step "Step 6: 发布前端静态站点"
    bash "$DEPLOY_DIR/deploy-web.sh"
fi

# ----- Step 7: 清理 -----
step "Step 7: 清理悬空镜像"
docker image prune -f >/dev/null 2>&1 || true
info "清理完成"

echo ""
info "=========================================="
info "  部署成功 ✓  $(date '+%Y-%m-%d %H:%M:%S')"
info "  健康检查: $HEALTH_URL"
info "  最近备份: $(cat "$BACKUP_DIR/latest.txt" 2>/dev/null || echo '无')"
info "=========================================="
