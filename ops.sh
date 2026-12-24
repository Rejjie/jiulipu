#!/usr/bin/env bash
# ============================================================
# 就离谱（jiulipu）运维统一入口
# 用法:
#   ./ops.sh prod [参数]   # 生产部署：转发到 deploy/prod/deploy.sh
#   ./ops.sh rollback      # 回滚到上一次成功部署的镜像
#   ./ops.sh web [参数]    # 构建并发布前端静态站点
#   ./ops.sh status        # 查看容器状态
#   ./ops.sh logs [服务]   # 跟踪容器日志
#   ./ops.sh --help        # 帮助
#
# 目录约定:
#   deploy/prod/  生产运维（deploy.sh、rollback.sh、deploy-web.sh、
#                 docker-compose.prod.yml、nginx/、.env.production）
# ============================================================
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
PROD_DIR="$ROOT/deploy/prod"
COMPOSE_FILE="$PROD_DIR/docker-compose.prod.yml"
ENV_FILE="$PROD_DIR/.env.production"

usage() {
    cat <<EOF
就离谱 运维统一入口

用法:
  ./ops.sh prod [参数]     生产部署（--no-pull / --no-cache / --with-web / --sync-nginx）
  ./ops.sh rollback        回滚到上一次成功部署的镜像
  ./ops.sh web [参数]      构建并发布前端静态站点（--no-build 只复制已有 dist）
  ./ops.sh status          查看容器状态
  ./ops.sh logs [服务]     跟踪日志（默认全部服务）
  ./ops.sh --help          显示本帮助

示例:
  ./ops.sh prod                 拉代码 + 构建 + 重启 + 健康检查
  ./ops.sh prod --no-pull       跳过 git pull（本机验证）
  ./ops.sh prod --with-web      后端部署后顺带发布前端
  ./ops.sh rollback             健康检查失败或手动回滚
EOF
}

error() { echo -e "\033[0;31m[ERROR]\033[0m $*" >&2; exit 1; }

detect_compose() {
    if docker compose version >/dev/null 2>&1; then
        echo "docker compose"
    elif command -v docker-compose >/dev/null 2>&1; then
        echo "docker-compose"
    else
        error "未检测到 Docker Compose（请安装 docker-compose-plugin）"
    fi
}

require_env() {
    [[ -f "$COMPOSE_FILE" ]] || error "缺少 $COMPOSE_FILE"
    [[ -f "$ENV_FILE" ]] || error "缺少 ${ENV_FILE}，请先执行: cp $PROD_DIR/.env.production.example $ENV_FILE 并填写"
    command -v docker >/dev/null 2>&1 || error "Docker 未安装"
}

cmd_compose() {
    require_env
    local compose
    compose="$(detect_compose)"
    $compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" "$@"
}

case "${1:-}" in
    prod)
        shift
        exec bash "$PROD_DIR/deploy.sh" "$@"
        ;;
    rollback)
        shift
        exec bash "$PROD_DIR/rollback.sh" "$@"
        ;;
    web)
        shift
        exec bash "$PROD_DIR/deploy-web.sh" "$@"
        ;;
    status)
        cmd_compose ps
        ;;
    logs)
        shift || true
        cmd_compose logs -f --tail=100 "$@"
        ;;
    --help|-h|"")
        usage
        ;;
    *)
        echo "[ERROR] 未知命令: ${1:-}"
        echo ""
        usage
        exit 1
        ;;
esac
