#!/usr/bin/env bash
set -euo pipefail

# ============================================================
# Lake 量化交易系统 - 一键初始化脚本
# ============================================================

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_DIR"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $1"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $1"; }
error() { echo -e "${RED}[ERROR]${NC} $1"; }

echo ""
echo "=============================================="
echo "  Lake 量化交易系统 - 环境初始化"
echo "=============================================="
echo ""

# --------------------------------------------------
# 1. 检查系统依赖
# --------------------------------------------------
info "检查系统依赖..."

# Go
if command -v go &>/dev/null; then
    GO_VER=$(go version | grep -oP 'go\K[0-9]+\.[0-9]+')
    info "  Go: $GO_VER ✅"
else
    error "  Go 未安装，请先安装 Go 1.21+"
    exit 1
fi

# Node.js (前端)
if command -v node &>/dev/null; then
    NODE_VER=$(node --version)
    info "  Node.js: $NODE_VER ✅"
else
    warn "  Node.js 未安装（仅前端需要，可跳过）"
fi

# Python3
if command -v python3 &>/dev/null; then
    PY_VER=$(python3 --version)
    info "  Python3: $PY_VER ✅"
else
    error "  Python3 未安装（AKShare 数据源需要）"
    exit 1
fi

# Docker (MySQL)
if command -v docker &>/dev/null; then
    DOCKER_VER=$(docker --version 2>/dev/null || echo "daemon not running")
    info "  Docker: $DOCKER_VER"
else
    warn "  Docker 未安装（需要 Docker 运行 MySQL）"
fi

echo ""

# --------------------------------------------------
# 2. Python 依赖
# --------------------------------------------------
info "安装 Python 依赖..."

if python3 -c "import akshare" &>/dev/null; then
    AK_VER=$(python3 -c "import akshare; print(akshare.__version__)" 2>/dev/null || echo "installed")
    info "  akshare: $AK_VER ✅"
else
    info "  安装 akshare..."
    pip3 install akshare -q
    info "  akshare 安装完成 ✅"
fi

# 安装缠论服务的 Python 依赖
if [ -f "$PROJECT_DIR/services/chan-service/requirements.txt" ]; then
    info "  安装 chan-service Python 依赖..."
    pip3 install -r "$PROJECT_DIR/services/chan-service/requirements.txt" -q
    info "  Python 依赖安装完成 ✅"
fi

echo ""

# --------------------------------------------------
# 3. 前端依赖
# --------------------------------------------------
if command -v node &>/dev/null && [ -f "$PROJECT_DIR/web/package.json" ]; then
    info "安装前端依赖..."
    cd "$PROJECT_DIR/web"
    if [ -d "node_modules" ]; then
        info "  node_modules 已存在，跳过安装"
    else
        npm install --silent 2>/dev/null || npm install
        info "  npm install 完成 ✅"
    fi
    cd "$PROJECT_DIR"
fi

echo ""

# --------------------------------------------------
# 4. Docker MySQL
# --------------------------------------------------
info "检查 MySQL 容器..."

MYSQL_CONTAINER="lemon-mysql"
MYSQL_ROOT_PASSWORD="${MYSQL_ROOT_PASSWORD:-change-me}"
MYSQL_DB="${MYSQL_DB:-stock_system}"

if docker ps --format '{{.Names}}' 2>/dev/null | grep -q "^$MYSQL_CONTAINER$"; then
    info "  MySQL 容器 ($MYSQL_CONTAINER) 运行中 ✅"
elif docker ps -a --format '{{.Names}}' 2>/dev/null | grep -q "^$MYSQL_CONTAINER$"; then
    info "  启动已有 MySQL 容器..."
    docker start $MYSQL_CONTAINER >/dev/null
    info "  MySQL 已启动 ✅"
else
    info "  创建 MySQL 容器..."
    docker run -d \
        --name $MYSQL_CONTAINER \
        -e MYSQL_ROOT_PASSWORD=$MYSQL_ROOT_PASSWORD \
        -e MYSQL_DATABASE=$MYSQL_DB \
        -p 3306:3306 \
        mysql:8.0 \
        --character-set-server=utf8mb4 \
        --collation-server=utf8mb4_unicode_ci \
        >/dev/null
    info "  MySQL 容器创建完成 ⏳ 等待就绪..."
    for i in $(seq 1 30); do
        if docker exec $MYSQL_CONTAINER mysqladmin ping -uroot -p$MYSQL_ROOT_PASSWORD --silent 2>/dev/null; then
            break
        fi
        sleep 2
    done
    info "  MySQL 就绪 ✅"
fi

echo ""

# --------------------------------------------------
# 5. 编译后端
# --------------------------------------------------
info "编译后端..."
cd "$PROJECT_DIR"
go build -o lake-server ./cmd/server/
info "  编译成功: ./lake-server ✅"

echo ""

# --------------------------------------------------
# 6. 构建前端
# --------------------------------------------------
if command -v node &>/dev/null && [ -d "$PROJECT_DIR/web/node_modules" ]; then
    info "构建前端..."
    cd "$PROJECT_DIR/web"
    npx vite build --quiet 2>/dev/null || npx vite build
    info "  前端构建完成 ✅"
    cd "$PROJECT_DIR"
fi

echo ""

# --------------------------------------------------
# 7. 初始化数据源配置
# --------------------------------------------------
info "初始化数据源配置..."
# AKShare 默认激活
mysql -h 127.0.0.1 -u root -p$MYSQL_ROOT_PASSWORD $MYSQL_DB -e "
    UPDATE provider SET is_active = 0;
    INSERT INTO provider (name, label, is_active, config)
    VALUES ('akshare', 'AKShare', 1, '{}')
    ON DUPLICATE KEY UPDATE is_active = 1;
" 2>/dev/null || warn "  DB 配置更新跳过（服务启动后自动 seed）"
info "  AKShare 已设为默认数据源 ✅"

echo ""
echo "=============================================="
echo "  初始化完成！启动服务:"
echo ""
echo "  ./lake-server"
echo ""
echo "  然后在浏览器打开:"
echo "  http://localhost:9080"
echo "=============================================="
echo ""
