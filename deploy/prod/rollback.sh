#!/usr/bin/env bash
# ============================================================
# 就离谱 回滚脚本
# ============================================================
# 回滚到 deploy.sh 备份的上一个镜像标签（.rollback/latest.txt）。
# 前后端镜像成对回滚，避免出现“后端旧、前端新”的半回滚状态。
# 用法：./ops.sh rollback
# ============================================================
set -euo pipefail

DEPLOY_DIR="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="$DEPLOY_DIR/docker-compose.prod.yml"
ENV_FILE="$DEPLOY_DIR/.env.production"
BACKUP_DIR="$DEPLOY_DIR/.rollback"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:19765/health}"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-90}"

GREEN='\033[0;32m'; YELLOW='\033[1;33m'; RED='\033[0;31m'; NC='\033[0m'
info()  { echo -e "${GREEN}[INFO]${NC}  $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

[[ -f "$ENV_FILE" ]] || error "缺少 $ENV_FILE"
[[ -f "$COMPOSE_FILE" ]] || error "缺少 $COMPOSE_FILE"
[[ -f "$BACKUP_DIR/latest.txt" ]] || error "没有备份记录，无法回滚（$BACKUP_DIR/latest.txt 不存在）"

BACKUP_TAG="$(cat "$BACKUP_DIR/latest.txt")"
ROLLED=0
for service in api web; do
    image="jiulipu-$service"
    if ! docker image inspect "$image:$BACKUP_TAG" >/dev/null 2>&1; then
        warn "备份镜像不存在：${image}:${BACKUP_TAG}（可能已被清理），跳过该服务"
        continue
    fi
    docker tag "$image:$BACKUP_TAG" "$image:latest"
    info "回滚 ${image}:latest → ${BACKUP_TAG}"
    ROLLED=1
done
[[ "$ROLLED" == 1 ]] || error "没有任何可回滚的备份镜像（${BACKUP_DIR}/latest.txt = ${BACKUP_TAG}）"

if docker compose version >/dev/null 2>&1; then
    COMPOSE_CMD="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
    COMPOSE_CMD="docker-compose"
else
    error "未检测到 Docker Compose"
fi
COMPOSE_EXEC="$COMPOSE_CMD -f $COMPOSE_FILE --env-file $ENV_FILE"

$COMPOSE_EXEC up -d --force-recreate --no-build --remove-orphans

info "等待服务恢复（最长 ${HEALTH_TIMEOUT}s）"
elapsed=0
while true; do
    if curl -sf --noproxy '*' --max-time 3 "$HEALTH_URL" 2>/dev/null | grep -q '"status":"ok"'; then
        info "回滚成功 ✓ ($HEALTH_URL)"
        exit 0
    fi
    if [[ "$elapsed" -ge "$HEALTH_TIMEOUT" ]]; then
        break
    fi
    sleep 3
    elapsed=$((elapsed + 3))
done

warn "回滚后仍未通过健康检查，请查看日志：$COMPOSE_EXEC logs --tail=100 api"
exit 1
