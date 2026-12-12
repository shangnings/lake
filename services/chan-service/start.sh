#!/bin/bash
# 缠论服务启动脚本
# 用法: cd /Users/shangning/project/lake && bash services/chan-service/start.sh

set -e

# 项目根目录（自动获取）
PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
CHAN_SERVICE_DIR="$PROJECT_ROOT/services/chan-service"
VENV_DIR="$PROJECT_ROOT/services/chan-service/.venv"
CHANPY_LIB="$PROJECT_ROOT/services/chan-service/trading/chanpy_lib"
PYTHON_PATH="${CHAN_PYTHON_PATH:-$(command -v python3.10 2>/dev/null || command -v python3.11 2>/dev/null || command -v python3 2>/dev/null)}"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m'

info() { echo -e "${GREEN}[OK]${NC} $*"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERR]${NC} $*"; }

# 检查 Python 可用
if [ -z "$PYTHON_PATH" ]; then
  error "未找到 Python。请设置 CHAN_PYTHON_PATH 环境变量"
  exit 1
fi

info "使用 Python: $( $PYTHON_PATH --version 2>&1 )"

# 检查依赖
if ! $PYTHON_PATH -c "from fastapi import FastAPI" 2>/dev/null; then
  error "fastapi 未安装。运行:"
  error "  cd $PROJECT_ROOT"
  if [ -d "$VENV_DIR" ]; then
    echo "  $VENV_DIR/bin/python -m pip install -r $CHAN_SERVICE_DIR/requirements.txt"
  else
    echo "  python -m pip install -r $CHAN_SERVICE_DIR/requirements.txt"
  fi
  exit 1
fi

# 启动服务
info "启动缠论服务 (端口 ${CHAN_SERVICE_PORT:-9081})..."

exec "$PYTHON_PATH" "$CHAN_SERVICE_DIR/main.py"
