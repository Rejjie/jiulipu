#!/usr/bin/env bash
# ============================================================
# 就离谱 前端静态站点发布脚本
# ============================================================
# 用 node:22-alpine 容器构建（VPS 无需安装 Node），再同步到 WEB_ROOT，
# 由宿主机 Nginx 直接托管。
#
# 用法：
#   ./ops.sh web             # 构建 + 发布
#   ./ops.sh web --no-build  # 跳过构建，只同步已有 apps/web/dist
# ============================================================
set -euo pipefail

DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$DEPLOY_DIR/../.." && pwd)"
ENV_FILE="$DEPLOY_DIR/.env.production"
DIST_DIR="$PROJECT_DIR/apps/web/dist"

GREEN='\033[0;32m'; YELLOW='\033[1;33m'; RED='\033[0;31m'; NC='\033[0m'
info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

NO_BUILD=0
for arg in "$@"; do
    case "$arg" in
        --no-build) NO_BUILD=1 ;;
        --help|-h)
            echo "用法: ./ops.sh web [--no-build]"
            exit 0
            ;;
        *) error "未知参数: $arg" ;;
    esac
done

# 从 .env.production 读取单个变量，避免 source 带特殊字符的 DSN
read_env() {
    local key="$1"
    [[ -f "$ENV_FILE" ]] || return 0
    grep -E "^${key}=" "$ENV_FILE" | tail -1 | cut -d= -f2- | sed -e 's/^"//' -e 's/"$//'
}

WEB_ROOT="${WEB_ROOT:-$(read_env WEB_ROOT)}"
VITE_API_BASE="${VITE_API_BASE:-$(read_env VITE_API_BASE)}"
WEB_ROOT="${WEB_ROOT:-/var/www/jiulipu}"

if [[ "$NO_BUILD" == 0 ]]; then
    command -v docker >/dev/null 2>&1 || error "Docker 未安装，无法构建前端"
    info "使用 node:22-alpine 构建前端（VITE_API_BASE='${VITE_API_BASE}'）"
    docker run --rm \
        -v "$PROJECT_DIR":/workspace \
        -w /workspace \
        -e CI=1 \
        -e "VITE_API_BASE=${VITE_API_BASE}" \
        node:22-alpine sh -c '
            set -e
            corepack enable
            corepack prepare pnpm@9 --activate
            pnpm install --frozen-lockfile
            pnpm --filter web build
        ' || error "前端构建失败"
else
    warn "跳过构建（--no-build），直接使用 $DIST_DIR"
fi

[[ -f "$DIST_DIR/index.html" ]] || error "未找到 $DIST_DIR/index.html，请先执行构建"

info "发布到 $WEB_ROOT"
mkdir -p "$WEB_ROOT"
if command -v rsync >/dev/null 2>&1; then
    rsync -a --delete "$DIST_DIR/" "$WEB_ROOT/"
else
    find "$WEB_ROOT" -mindepth 1 -delete
    cp -a "$DIST_DIR/." "$WEB_ROOT/"
fi

info "前端发布完成 ✓"
info "确认 Nginx root 指向 ${WEB_ROOT}，且 CORS_ORIGIN 包含最终访问域名"
