#!/bin/bash

# 命令执行耗时记录脚本
# 使用方法: ./timer.sh "命令描述" "要执行的命令"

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
START_TIME=$(date +%s.%N)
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
END_TIME=$(date +%s.%N)
END_DATE=$(date '+%Y-%m-%d %H:%M:%S')

# 计算耗时
ELAPSED_TIME=$(echo "$END_TIME - $START_TIME" | bc -l)

# 格式化耗时显示
if (( $(echo "$ELAPSED_TIME < 1" | bc -l) )); then
    # 小于1秒，显示毫秒
    ELAPSED_MS=$(echo "$ELAPSED_TIME * 1000" | bc -l)
    ELAPSED_DISPLAY=$(printf "%.2f ms" $ELAPSED_MS)
elif (( $(echo "$ELAPSED_TIME < 60" | bc -l) )); then
    # 小于1分钟，显示秒
    ELAPSED_DISPLAY=$(printf "%.2f 秒" $ELAPSED_TIME)
elif (( $(echo "$ELAPSED_TIME < 3600" | bc -l) )); then
    # 小于1小时，显示分:秒
    MINUTES=$(echo "$ELAPSED_TIME / 60" | bc -l | cut -d. -f1)
    SECONDS=$(echo "$ELAPSED_TIME % 60" | bc -l)
    ELAPSED_DISPLAY=$(printf "%d分 %.2f秒" $MINUTES $SECONDS)
else
    # 大于1小时，显示时:分:秒
    HOURS=$(echo "$ELAPSED_TIME / 3600" | bc -l | cut -d. -f1)
    MINUTES=$(echo "($ELAPSED_TIME % 3600) / 60" | bc -l | cut -d. -f1)
    SECONDS=$(echo "$ELAPSED_TIME % 60" | bc -l)
    ELAPSED_DISPLAY=$(printf "%d时 %d分 %.2f秒" $HOURS $MINUTES $SECONDS)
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
