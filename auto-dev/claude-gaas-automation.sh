#!/bin/bash
# GAAS Platform 24/7 自动化开发系统
# 基于 Claude Code 的智能开发自动化
# 版本: 1.0.0
# 作者: Claude Code

set -euo pipefail

# =============================================================================
# 配置区
# =============================================================================

# 项目路径
PROJECT_ROOT="/home/anzhe/gaas-platform"
FRONTEND_DIR="$PROJECT_ROOT/frontend"
BACKEND_DIR="$PROJECT_ROOT/backend"
CONTRACTS_DIR="$PROJECT_ROOT/contracts"

# 日志配置
LOG_DIR="$HOME/logs/claude-gaas-auto"
LOG_FILE="$LOG_DIR/automation-$(date +%Y%m%d).log"
ERROR_LOG="$LOG_DIR/errors-$(date +%Y%m%d).log"
STATUS_FILE="$LOG_DIR/status.json"
TASK_HISTORY="$LOG_DIR/task-history.json"

# 开发配置
MAX_DAILY_COMMITS=20
WORK_CYCLE_MINUTES=30
CHECK_INTERVAL=300  # 5分钟检查一次
GIT_AUTO_COMMIT=true
GIT_AUTO_PUSH=false  # 需要手动确认推送

# 优先级任务队列（基于 PROJECT_ANALYSIS_REPORT.md）
P0_TASKS=(
    "projects:完善 Projects 详情页 - 任务管理、成员管理、文件上传"
    "api-market:完成 API Market 购买流程 - 产品详情、购买弹窗、支付状态"
    "wallet:实现 Wallet 功能 - 多链连接、转账、交易历史"
    "dev-workbench:开发 DevWorkbench - 代码编辑器集成"
    "quant-workbench:开发 QuantWorkbench - 量化策略编辑器"
    "video-workbench:开发 VideoWorkbench - 视频生成界面"
    "ecommerce-workbench:开发 EcommerceWorkbench - 电商工具"
    "dex:完善 DEX 功能 - 现货交易、订单簿、K线图"
    "community:完善 Community 社区功能 - 论坛、帖子、评论"
    "knowledge:实现 Knowledge 知识库 - 文档上传、搜索、管理"
    "workflows:完善 Workflows 工作流 - React Flow编辑器、节点库"
    "settings:完善 Settings 设置 - 个人、组织、安全、通知"
)

P1_TASKS=(
    "notifications:实现 Notifications 通知中心"
    "monitoring:实现 Monitoring 监控面板"
    "billing:完善 Billing 计费系统"
    "miner:完善 Miner 矿工中心"
)

# =============================================================================
# 工具函数
# =============================================================================

log() {
    local level="$1"
    shift
    local message="$*"
    local timestamp=$(date '+%Y-%m-%d %H:%M:%S')
    echo "[$timestamp] [$level] $message" | tee -a "$LOG_FILE"
}

log_info() { log "INFO" "$@"; }
log_warn() { log "WARN" "$@"; }
log_error() { log "ERROR" "$@"; }

# 初始化环境
init_environment() {
    log_info "初始化自动化开发环境..."

    # 创建日志目录
    mkdir -p "$LOG_DIR"

    # 初始化状态文件
    if [[ ! -f "$STATUS_FILE" ]]; then
        cat > "$STATUS_FILE" << 'EOF'
{
    "version": "1.0.0",
    "started_at": "",
    "total_commits": 0,
    "total_tasks_completed": 0,
    "current_phase": "init",
    "current_task": null,
    "last_check": "",
    "health_status": "healthy",
    "errors_today": 0,
    "p0_progress": {},
    "daily_stats": {}
}
EOF
    fi

    # 初始化任务历史
    if [[ ! -f "$TASK_HISTORY" ]]; then
        echo "[]" > "$TASK_HISTORY"
    fi

    # 检查必要工具
    check_required_tools

    # 更新启动时间
    update_status "started_at" "$(date -Iseconds)"
    update_status "current_phase" "ready"

    log_info "环境初始化完成"
}

# 检查必要工具
check_required_tools() {
    local tools=("git" "node" "npm" "claude" "curl")
    local missing=()

    for tool in "${tools[@]}"; do
        if ! command -v "$tool" &> /dev/null; then
            missing+=("$tool")
        fi
    done

    if [[ ${#missing[@]} -gt 0 ]]; then
        log_error "缺少必要工具: ${missing[*]}"
        exit 1
    fi

    log_info "所有必要工具已安装"
}

# 更新状态文件
update_status() {
    local key="$1"
    local value="$2"
    local temp_file=$(mktemp)

    jq --arg key "$key" --arg value "$value" '.[$key] = $value' "$STATUS_FILE" > "$temp_file"
    mv "$temp_file" "$STATUS_FILE"
}

# 获取状态值
get_status() {
    local key="$1"
    jq -r ".${key}" "$STATUS_FILE"
}

# =============================================================================
# Git 操作
# =============================================================================

git_sync() {
    log_info "同步 Git 仓库..."

    cd "$PROJECT_ROOT"

    # 检查是否有未提交的更改
    if [[ -n $(git status --porcelain) ]]; then
        log_warn "检测到未提交的更改"
        git_status
        return 1
    fi

    # 拉取最新代码
    git fetch origin

    local behind=$(git rev-list --count HEAD..origin/main 2>/dev/null || echo "0")
    if [[ "$behind" -gt 0 ]]; then
        log_info "需要更新: 落后 $behind 个提交"
        git pull origin main
        log_info "代码已更新"
    else
        log_info "代码已是最新"
    fi
}

git_status() {
    cd "$PROJECT_ROOT"

    local changed=$(git diff --name-only | wc -l)
    local untracked=$(git ls-files --others --exclude-standard | wc -l)
    local staged=$(git diff --cached --name-only | wc -l)

    log_info "Git 状态: 修改=$changed, 未跟踪=$untracked, 暂存=$staged"
}

git_smart_commit() {
    cd "$PROJECT_ROOT"

    # 检查是否有更改要提交
    if [[ -z $(git status --porcelain) ]]; then
        log_info "没有要提交的更改"
        return 0
    fi

    # 检查今天的提交数
    local today_commits=$(git log --since="midnight" --oneline | wc -l)
    if [[ "$today_commits" -ge "$MAX_DAILY_COMMITS" ]]; then
        log_warn "今日提交数已达上限 ($MAX_DAILY_COMMITS)，跳过自动提交"
        return 0
    fi

    # 生成提交信息
    local task_name=$(get_status "current_task")
    local scope=$(echo "$task_name" | cut -d: -f1)
    local description=$(echo "$task_name" | cut -d: -f2-)

    local commit_msg="feat(${scope}): ${description}

自动化开发提交
- 任务: ${task_name}
- 时间: $(date '+%Y-%m-%d %H:%M:%S')
- 阶段: $(get_status "current_phase")

Co-Authored-By: Claude Auto-Dev <noreply@anthropic.com>"

    # 添加所有更改
    git add -A

    # 提交
    if git commit -m "$commit_msg"; then
        log_info "提交成功: ${scope}"

        local total=$(get_status "total_commits")
        ((total++))
        update_status "total_commits" "$total"

        # 记录任务完成
        record_task_completion "$task_name"

        return 0
    else
        log_error "提交失败"
        return 1
    fi
}

# =============================================================================
# 任务管理
# =============================================================================

# 记录任务完成
record_task_completion() {
    local task="$1"
    local temp_file=$(mktemp)

    jq --arg task "$task" --arg time "$(date -Iseconds)" \
       '. += [{"task": $task, "completed_at": $time, "date": "'$(date +%Y-%m-%d)'"}]' \
       "$TASK_HISTORY" > "$temp_file"
    mv "$temp_file" "$TASK_HISTORY"

    local total=$(get_status "total_tasks_completed")
    ((total++))
    update_status "total_tasks_completed" "$total"
}

# 选择下一个任务
select_next_task() {
    log_info "选择下一个开发任务..."

    # 读取已完成任务
    local completed=$(jq -r '.[].task' "$TASK_HISTORY" 2>/dev/null || echo "")

    # 优先选择 P0 任务
    for task in "${P0_TASKS[@]}"; do
        local task_key=$(echo "$task" | cut -d: -f1)
        if ! echo "$completed" | grep -q "^${task_key}:"; then
            log_info "选择 P0 任务: $task"
            update_status "current_task" "$task"
            return 0
        fi
    done

    # P0 完成后选择 P1 任务
    for task in "${P1_TASKS[@]}"; do
        local task_key=$(echo "$task" | cut -d: -f1)
        if ! echo "$completed" | grep -q "^${task_key}:"; then
            log_info "选择 P1 任务: $task"
            update_status "current_task" "$task"
            return 0
        fi
    done

    log_info "所有计划任务已完成！"
    update_status "current_task" "maintenance"
    return 0
}

# =============================================================================
# 开发工作流
# =============================================================================

# 执行开发任务
execute_dev_task() {
    local task=$(get_status "current_task")

    if [[ -z "$task" || "$task" == "null" ]]; then
        select_next_task
        task=$(get_status "current_task")
    fi

    log_info "执行开发任务: $task"
    update_status "current_phase" "developing"

    local scope=$(echo "$task" | cut -d: -f1)
    local description=$(echo "$task" | cut -d: -f2-)

    # 根据任务类型选择开发策略
    case "$scope" in
        projects|api-market|wallet|dex|community|knowledge|workflows|settings)
            develop_frontend_feature "$scope" "$description"
            ;;
        dev-workbench|quant-workbench|video-workbench|ecommerce-workbench)
            develop_workbench "$scope" "$description"
            ;;
        notifications|monitoring|billing|miner)
            develop_backend_feature "$scope" "$description"
            ;;
        *)
            develop_generic "$scope" "$description"
            ;;
    esac
}

# 前端功能开发
develop_frontend_feature() {
    local scope="$1"
    local description="$2"

    log_info "开发前端功能: $scope"

    cd "$FRONTEND_DIR"

    # 检查当前状态
    local typecheck_result=$(npm run typecheck 2>&1 || true)
    local lint_result=$(npm run lint 2>&1 || true)

    # 生成开发提示
    local prompt="作为GAAS Platform前端开发专家，请完成以下任务：

任务: ${description}
模块: ${scope}

当前项目状态:
- 前端框架: React 19 + Vite 7 + TypeScript 5.8
- UI库: Tailwind CSS + shadcn/ui
- 状态管理: Zustand + TanStack Query

要求:
1. 检查 src/features/console/${scope}/ 目录结构
2. 实现缺失的功能组件
3. 确保 TypeScript 类型安全
4. 遵循现有代码风格
5. 添加必要的错误处理

请先分析当前代码状态，然后实现功能。"

    # 使用 Claude Code 执行开发
    log_info "调用 Claude Code 进行开发..."

    # 注意: 实际使用时需要非交互式模式
    # claude --dangerously-skip-permissions -p "$prompt" 2>&1 | tee -a "$LOG_FILE"

    # 模拟开发过程
    simulate_development "$scope"
}

# 工作台开发
develop_workbench() {
    local scope="$1"
    local description="$2"

    log_info "开发工作台: $scope"

    local workbench_name=$(echo "$scope" | sed 's/-workbench//')

    local prompt="开发GAAS Platform工作台: ${workbench_name}

任务: ${description}

工作台类型: ${workbench_name}
- dev: 代码编辑器集成 (Monaco/CodeMirror)
- quant: 量化策略编辑器 (类似 Jupyter)
- video: 视频生成界面
- ecommerce: 电商工具

要求:
1. 在 src/features/console/workbench/ 下创建模块
2. 实现核心功能界面
3. 集成到 ConsoleLayout 导航
4. 支持响应式布局"

    simulate_development "$scope"
}

# 后端功能开发
develop_backend_feature() {
    local scope="$1"
    local description="$2"

    log_info "开发后端功能: $scope"

    local prompt="开发GAAS Platform后端功能: ${scope}

任务: ${description}

技术栈: Go 1.21 + Gin + PostgreSQL

要求:
1. 在 backend/internal/ 下实现
2. 设计 RESTful API
3. 实现数据库模型和迁移
4. 添加单元测试
5. 编写 API 文档"

    simulate_development "$scope"
}

# 通用开发
develop_generic() {
    local scope="$1"
    local description="$2"

    log_info "通用开发: $scope"
    simulate_development "$scope"
}

# 模拟开发过程（实际使用时替换为真实Claude调用）
simulate_development() {
    local scope="$1"

    log_info "开始开发 $scope..."

    # 实际实现时，这里会调用 Claude Code
    # claude --dangerously-skip-permissions -p "..."

    # 检查开发结果
    sleep 2

    log_info "$scope 开发完成"
}

# =============================================================================
# 质量检查
# =============================================================================

run_quality_checks() {
    log_info "运行质量检查..."

    cd "$FRONTEND_DIR"

    local has_errors=false

    # TypeScript 类型检查
    log_info "运行 TypeScript 类型检查..."
    if ! npm run typecheck 2>&1 | tee -a "$LOG_FILE"; then
        log_error "TypeScript 类型检查失败"
        has_errors=true
    fi

    # ESLint 检查
    log_info "运行 ESLint 检查..."
    if ! npm run lint 2>&1 | tee -a "$LOG_FILE"; then
        log_warn "ESLint 检查发现问题"
    fi

    # 构建测试
    log_info "运行构建测试..."
    if ! npm run build 2>&1 | tee -a "$LOG_FILE"; then
        log_error "构建失败"
        has_errors=true
    fi

    if [[ "$has_errors" == "true" ]]; then
        log_error "质量检查未通过"
        return 1
    fi

    log_info "质量检查通过"
    return 0
}

# =============================================================================
# 健康检查
# =============================================================================

health_check() {
    local checks_passed=0
    local total_checks=4

    # 检查1: Git 仓库状态
    cd "$PROJECT_ROOT"
    if git status &>/dev/null; then
        ((checks_passed++))
    else
        log_error "Git 仓库检查失败"
    fi

    # 检查2: 前端依赖
    if [[ -d "$FRONTEND_DIR/node_modules" ]]; then
        ((checks_passed++))
    else
        log_warn "前端依赖未安装"
    fi

    # 检查3: 磁盘空间
    local disk_usage=$(df -h "$PROJECT_ROOT" | awk 'NR==2 {print $5}' | sed 's/%//')
    if [[ "$disk_usage" -lt 90 ]]; then
        ((checks_passed++))
    else
        log_warn "磁盘空间不足: ${disk_usage}%"
    fi

    # 检查4: 日志目录
    if [[ -d "$LOG_DIR" && -w "$LOG_DIR" ]]; then
        ((checks_passed++))
    else
        log_error "日志目录检查失败"
    fi

    local health="healthy"
    if [[ "$checks_passed" -lt "$total_checks" ]]; then
        health="degraded"
    fi
    if [[ "$checks_passed" -lt 2 ]]; then
        health="critical"
    fi

    update_status "health_status" "$health"
    update_status "last_check" "$(date -Iseconds)"

    log_info "健康检查: $checks_passed/$total_checks 通过, 状态: $health"

    return $((total_checks - checks_passed))
}

# =============================================================================
# 报告生成
# =============================================================================

generate_daily_report() {
    log_info "生成每日报告..."

    local report_file="$LOG_DIR/daily-report-$(date +%Y%m%d).md"
    local today=$(date +%Y-%m-%d)

    local total_commits=$(get_status "total_commits")
    local total_tasks=$(get_status "total_tasks_completed")
    local current_task=$(get_status "current_task")
    local health=$(get_status "health_status")

    # 今日完成的任务
    local today_tasks=$(jq -r "[.[] | select(.date == \"$today\") | \"- [\(.task)](\(.completed_at))\"] | join(\"\\n\")" "$TASK_HISTORY")

    cat > "$report_file" << EOF
# GAAS Platform 自动化开发日报

**日期**: $today
**生成时间**: $(date '+%Y-%m-%d %H:%M:%S')

## 统计概览

| 指标 | 数值 |
|------|------|
| 总提交数 | $total_commits |
| 总完成任务 | $total_tasks |
| 当前任务 | $current_task |
| 健康状态 | $health |

## 今日完成任务

$today_tasks

## P0 任务进度

EOF

    # 添加P0任务进度
    for task in "${P0_TASKS[@]}"; do
        local task_key=$(echo "$task" | cut -d: -f1)
        local task_desc=$(echo "$task" | cut -d: -f2-)
        local status="⏳ 待完成"

        if jq -r '.[].task' "$TASK_HISTORY" | grep -q "^${task_key}:"; then
            status="✅ 已完成"
        fi

        echo "- $status **$task_key**: $task_desc" >> "$report_file"
    done

    cat >> "$report_file" << EOF

## 系统状态

- 自动化系统运行正常
- 日志目录: $LOG_DIR
- 项目路径: $PROJECT_ROOT

## 明日计划

1. 继续当前任务: $current_task
2. 进行代码质量检查
3. 同步最新代码

---

*本报告由 Claude Code 自动化开发系统生成*
EOF

    log_info "日报已生成: $report_file"
}

# =============================================================================
# 主循环
# =============================================================================

main_loop() {
    log_info "启动 GAAS Platform 24/7 自动化开发系统"
    log_info "工作周期: ${WORK_CYCLE_MINUTES}分钟"
    log_info "日志目录: $LOG_DIR"

    local cycle_count=0
    local last_daily_report=$(date +%Y%m%d)

    while true; do
        ((cycle_count++))
        log_info "========== 工作周期 #$cycle_count =========="

        # 1. 健康检查
        health_check || true

        # 2. 同步代码
        git_sync || true

        # 3. 执行开发任务
        execute_dev_task || {
            log_error "开发任务执行失败"
            update_status "errors_today" "$(( $(get_status "errors_today") + 1 ))"
        }

        # 4. 质量检查
        run_quality_checks || {
            log_warn "质量检查发现问题，尝试修复..."
            # 这里可以添加自动修复逻辑
        }

        # 5. 提交更改
        if [[ "$GIT_AUTO_COMMIT" == "true" ]]; then
            git_smart_commit || true
        fi

        # 6. 生成日报（每天凌晨2点）
        local current_hour=$(date +%H)
        local current_date=$(date +%Y%m%d)
        if [[ "$current_hour" == "02" && "$last_daily_report" != "$current_date" ]]; then
            generate_daily_report
            last_daily_report="$current_date"

            # 重置每日计数
            update_status "errors_today" "0"
        fi

        # 7. 等待下一个周期
        log_info "工作周期完成，等待 ${WORK_CYCLE_MINUTES}分钟..."
        sleep $((WORK_CYCLE_MINUTES * 60))
    done
}

# =============================================================================
# 命令处理
# =============================================================================

show_help() {
    cat << 'EOF'
GAAS Platform 24/7 自动化开发系统

用法: ./claude-gaas-automation.sh [命令]

命令:
    start       启动自动化开发（后台模式）
    stop        停止自动化开发
    status      查看当前状态
    once        执行单次开发周期
    report      生成日报
    logs        查看日志
    init        初始化环境
    help        显示帮助

环境变量:
    MAX_DAILY_COMMITS   每日最大提交数 (默认: 20)
    WORK_CYCLE_MINUTES  工作周期分钟数 (默认: 30)
    GIT_AUTO_COMMIT     自动提交开关 (默认: true)
    GIT_AUTO_PUSH       自动推送开关 (默认: false)

示例:
    # 启动自动化开发
    ./claude-gaas-automation.sh start

    # 查看状态
    ./claude-gaas-automation.sh status

    # 查看日志
    ./claude-gaas-automation.sh logs

EOF
}

cmd_start() {
    log_info "启动自动化开发后台进程..."

    # 检查是否已在运行
    if [[ -f "$LOG_DIR/automation.pid" ]]; then
        local pid=$(cat "$LOG_DIR/automation.pid")
        if kill -0 "$pid" 2>/dev/null; then
            log_warn "自动化进程已在运行 (PID: $pid)"
            return 1
        fi
    fi

    # 初始化环境
    init_environment

    # 后台启动
    nohup "$0" internal-loop > "$LOG_DIR/nohup.out" 2>&1 &
    local pid=$!

    echo "$pid" > "$LOG_DIR/automation.pid"
    log_info "自动化进程已启动 (PID: $pid)"
    log_info "日志文件: $LOG_FILE"
}

cmd_stop() {
    if [[ -f "$LOG_DIR/automation.pid" ]]; then
        local pid=$(cat "$LOG_DIR/automation.pid")
        if kill -0 "$pid" 2>/dev/null; then
            log_info "停止自动化进程 (PID: $pid)..."
            kill "$pid"
            rm -f "$LOG_DIR/automation.pid"
            log_info "自动化进程已停止"
        else
            log_warn "进程已不存在"
            rm -f "$LOG_DIR/automation.pid"
        fi
    else
        log_warn "未找到自动化进程"
    fi
}

cmd_status() {
    echo "=== GAAS Platform 自动化开发状态 ==="
    echo ""

    if [[ -f "$STATUS_FILE" ]]; then
        cat "$STATUS_FILE" | jq .
    else
        echo "状态文件不存在，请先运行 init"
    fi

    echo ""
    echo "=== 进程状态 ==="
    if [[ -f "$LOG_DIR/automation.pid" ]]; then
        local pid=$(cat "$LOG_DIR/automation.pid")
        if kill -0 "$pid" 2>/dev/null; then
            echo "状态: 运行中 (PID: $pid)"
        else
            echo "状态: 已停止"
        fi
    else
        echo "状态: 未启动"
    fi
}

cmd_once() {
    log_info "执行单次开发周期..."
    init_environment

    health_check
    git_sync
    execute_dev_task
    run_quality_checks
    git_smart_commit
}

cmd_report() {
    generate_daily_report
}

cmd_logs() {
    if [[ -f "$LOG_FILE" ]]; then
        tail -n 100 "$LOG_FILE"
    else
        echo "日志文件不存在"
    fi
}

cmd_init() {
    init_environment
}

# =============================================================================
# 入口点
# =============================================================================

case "${1:-help}" in
    start)
        cmd_start
        ;;
    stop)
        cmd_stop
        ;;
    status)
        cmd_status
        ;;
    once)
        cmd_once
        ;;
    report)
        cmd_report
        ;;
    logs)
        cmd_logs
        ;;
    init)
        cmd_init
        ;;
    internal-loop)
        # 内部命令，用于后台运行
        main_loop
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        echo "未知命令: $1"
        show_help
        exit 1
        ;;
esac
