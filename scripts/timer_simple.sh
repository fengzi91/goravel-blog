#!/bin/bash

# 简化版命令执行耗时记录脚本
# 使用方法: ./timer_simple.sh "命令描述" "要执行的命令"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# 检查参数
if [ $# -lt 2 ]; then
    echo -e "${RED}错误: 参数不足${NC}"
    echo -e "${YELLOW}使用方法:${NC}"
    echo -e "  $0 \"命令描述\" \"要执行的命令\""
    echo -e ""
    echo -e "${YELLOW}示例:${NC}"
    echo -e "  $0 \"构建前端\" \"npm run build\""
    echo -e "  $0 \"运行测试\" \"go test ./...\""
    echo -e "  $0 \"启动服务\" \"go run main.go\""
    exit 1
fi

# 获取参数
DESCRIPTION="$1"
COMMAND="$2"

# 记录开始时间
START_TIME=$(date +%s)
START_DATE=$(date '+%Y-%m-%d %H:%M:%S')

echo -e "${CYAN}========================================${NC}"
echo -e "${BLUE}开始执行: ${YELLOW}$DESCRIPTION${NC}"
echo -e "${BLUE}执行命令: ${GREEN}$COMMAND${NC}"
echo -e "${BLUE}开始时间: ${PURPLE}$START_DATE${NC}"
echo -e "${CYAN}========================================${NC}"

# 执行命令并捕获退出状态
eval "$COMMAND"
EXIT_STATUS=$?

# 记录结束时间
END_TIME=$(date +%s)
END_DATE=$(date '+%Y-%m-%d %H:%M:%S')

# 计算耗时（秒）
ELAPSED_SECONDS=$((END_TIME - START_TIME))

# 格式化耗时显示
if [ $ELAPSED_SECONDS -lt 60 ]; then
    # 小于1分钟，显示秒
    ELAPSED_DISPLAY="${ELAPSED_SECONDS} 秒"
elif [ $ELAPSED_SECONDS -lt 3600 ]; then
    # 小于1小时，显示分:秒
    MINUTES=$((ELAPSED_SECONDS / 60))
    SECONDS=$((ELAPSED_SECONDS % 60))
    ELAPSED_DISPLAY="${MINUTES}分 ${SECONDS}秒"
else
    # 大于1小时，显示时:分:秒
    HOURS=$((ELAPSED_SECONDS / 3600))
    MINUTES=$(((ELAPSED_SECONDS % 3600) / 60))
    SECONDS=$((ELAPSED_SECONDS % 60))
    ELAPSED_DISPLAY="${HOURS}时 ${MINUTES}分 ${SECONDS}秒"
fi

echo -e "${CYAN}========================================${NC}"
echo -e "${BLUE}执行完成: ${YELLOW}$DESCRIPTION${NC}"
echo -e "${BLUE}结束时间: ${PURPLE}$END_DATE${NC}"
echo -e "${BLUE}总耗时: ${GREEN}$ELAPSED_DISPLAY${NC}"

# 根据退出状态显示结果
if [ $EXIT_STATUS -eq 0 ]; then
    echo -e "${BLUE}执行状态: ${GREEN}成功 ✓${NC}"
else
    echo -e "${BLUE}执行状态: ${RED}失败 ✗ (退出码: $EXIT_STATUS)${NC}"
fi
echo -e "${CYAN}========================================${NC}"

# 记录到日志文件（可选）
LOG_FILE="command_timer.log"
LOG_ENTRY="[$(date '+%Y-%m-%d %H:%M:%S')] $DESCRIPTION - 耗时: $ELAPSED_DISPLAY - 状态: $([ $EXIT_STATUS -eq 0 ] && echo '成功' || echo '失败')"
echo "$LOG_ENTRY" >> "$LOG_FILE"

# 返回原命令的退出状态
exit $EXIT_STATUS 
