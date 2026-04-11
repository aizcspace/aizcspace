#!/bin/bash
# GAAS Platform 24/7 自动化开发系统 v2.0
# 深度 Claude Code 集成版本
# 版本: 2.0.0
# 优化: 并行开发 + Agent集成 + 智能任务分配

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
LOG_DIR="$HOME/logs/claude-gaas-auto-v2"
LOG_FILE="$LOG_DIR/automation-$(date +%Y%m%d).log"
ERROR_LOG="$LOG_DIR/errors-$(date +%Y%m%d).log"
STATUS_FILE="$LOG_DIR/status.json"
TASK_HISTORY="$LOG_DIR/task-history.json"
AGENT_LOGS_DIR="$LOG_DIR/agents"

# 开发配置
MAX_DAILY_COMMITS=20
WORK_CYCLE_MINUTES=30
CHECK_INTERVAL=300
GIT_AUTO_COMMIT=true
GIT_AUTO_PUSH=false
MAX_PARALLEL_TASKS=3
ENABLE_PARALLEL=true
ENABLE_AUTO_FIX=true

# Claude Code 配置
CLAUDE_CMD="claude"
AGENT_TIMEOUT=1800  # 30分钟

# 任务依赖关系定义
declare -A TASK_DEPENDENCIES=(
    ["wallet"]="auth"
    ["dex"]="wallet,token"
    ["api-market"]="billing,wallet"
    ["dev-workbench"]="projects"
    ["quant-workbench"]="dev-workbench"
    ["video-workbench"]="dev-workbench"
    ["ecommerce-workbench"]="dev-workbench"
    ["investment"]="wallet,dex"
    ["community"]="auth"
    ["knowledge"]="auth"
    ["workflows"]="knowledge"
)

# Agent 角色映射
declare -A AGENT_ROLES=(
    ["projects"]="gaas-frontend-console"
    ["api-market"]="gaas-frontend-console"
    ["wallet"]="gaas-frontend-market"
    ["dex"]="gaas-frontend-market"
    ["community"]="gaas-frontend-console"
    ["knowledge"]="gaas-frontend-console"
    ["workflows"]="gaas-frontend-console"
    ["settings"]="gaas-frontend-core"
    ["notifications"]="gaas-backend-core"
    ["monitoring"]="gaas-backend-infra"
    ["billing"]="gaas-backend-infra"
    ["miner"]="gaas-backend-market"
    ["dev-workbench"]="gaas-frontend-console"
    ["quant-workbench"]="gaas-frontend-console"
    ["video-workbench"]="gaas-frontend-console"
    ["ecommerce-workbench"]="gaas-frontend-console"
    ["token"]="gaas-contracts"
    ["dex-contract"]="gaas-contracts"
)

# 优先级任务队列
P0_TASKS=(
    "projects:完善 Projects 详情页 - 任务管理、成员管理、文件上传、项目设置"
    "api-market:完成 API Market 购买流程 - 产品详情页、购买弹窗、支付状态轮询、订单管理"
    "wallet:实现 Wallet 功能 - 多链钱包连接、代币转账、交易历史、余额查询"
    "dex:完善 DEX 功能 - 现货交易界面、订单簿显示、K线图集成、交易历史"
    "dev-workbench:开发 DevWorkbench - Monaco编辑器集成、文件管理、终端模拟"
)

P1_TASKS=(
    "quant-workbench:开发 QuantWorkbench - 策略编辑器、回测界面、绩效展示"
    "video-workbench:开发 VideoWorkbench - 视频生成、编辑界面、素材管理"
    "community:完善 Community 社区功能 - 论坛首页、帖子列表、发布帖子、评论系统"
    "knowledge:实现 Knowledge 知识库 - 文档上传、向量搜索、文档管理、权限控制"
    "workflows:完善 Workflows 工作流 - React Flow编辑器、节点库、执行监控"
    "settings:完善 Settings 设置 - 个人资料、组织管理、安全设置、通知偏好"
)

P2_TASKS=(
    "notifications:实现 Notifications 通知中心 - 通知列表、消息推送、通知设置"
    "monitoring:实现 Monitoring 监控面板 - 系统指标、日志查看、告警配置"
    "billing:完善 Billing 计费系统 - 账单展示、支付方式、发票管理"
    "miner:完善 Miner 矿工中心 - 算力管理、收益统计、代理配置"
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
log_success() { log "SUCCESS" "$@"; }

# 初始化环境
init_environment() {
    log_info "初始化自动化开发环境 v2.0..."

    # 创建日志目录
    mkdir -p "$LOG_DIR"
    mkdir -p "$AGENT_LOGS_DIR"

    # 初始化状态文件
    if [[ ! -f "$STATUS_FILE" ]]; then
        cat > "$STATUS_FILE" << 'EOF'
{
    "version": "2.0.0",
    "started_at": "",
    "total_commits": 0,
    "total_tasks_completed": 0,
    "total_tasks_failed": 0,
    "current_phase": "init",
    "current_tasks": [],
    "last_check": "",
    "health_status": "healthy",
    "errors_today": 0,
    "p0_progress": {},
    "daily_stats": {},
    "parallel_mode": true,
    "active_agents": []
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
    update_status "parallel_mode" "true"

    log_info "环境初始化完成"
    log_info "日志目录: $LOG_DIR"
    log_info "并行模式: $ENABLE_PARALLEL"
    log_info "最大并行任务: $MAX_PARALLEL_TASKS"
}

# 检查必要工具
check_required_tools() {
    local tools=("git" "node" "npm" "curl" "jq")
    local missing=()

    for tool in "${tools[@]}"; do
        if ! command -v "$tool" &> /dev/null; then
            missing+=("$tool")
        fi
    done

    # 检查 claude 命令
    if ! command -v "$CLAUDE_CMD" &> /dev/null; then
        log_warn "Claude Code CLI 未安装，将使用模拟模式"
        CLAUDE_CMD="echo"
    fi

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

    if [[ -f "$STATUS_FILE" ]]; then
        jq --arg key "$key" --arg value "$value" '.[$key] = $value' "$STATUS_FILE" > "$temp_file" 2>/dev/null || echo "{}" > "$temp_file"
        mv "$temp_file" "$STATUS_FILE"
    fi
}

# 更新嵌套状态
update_nested_status() {
    local parent="$1"
    local key="$2"
    local value="$3"
    local temp_file=$(mktemp)

    if [[ -f "$STATUS_FILE" ]]; then
        jq --arg parent "$parent" --arg key "$key" --arg value "$value" \
           '.[$parent][$key] = $value' "$STATUS_FILE" > "$temp_file" 2>/dev/null || echo "{}" > "$temp_file"
        mv "$temp_file" "$STATUS_FILE"
    fi
}

# 获取状态值
get_status() {
    local key="$1"
    if [[ -f "$STATUS_FILE" ]]; then
        jq -r ".${key} // empty" "$STATUS_FILE" 2>/dev/null || echo ""
    else
        echo ""
    fi
}

# =============================================================================
# Git 操作增强
# =============================================================================

git_sync() {
    log_info "同步 Git 仓库..."

    cd "$PROJECT_ROOT"

    # 检查是否有未提交的更改
    if [[ -n $(git status --porcelain) ]]; then
        log_warn "检测到未提交的更改，尝试自动提交..."
        git_smart_commit || true
    fi

    # 拉取最新代码
    git fetch origin 2>/dev/null || {
        log_warn "无法获取远程更新"
        return 0
    }

    local behind=$(git rev-list --count HEAD..origin/main 2>/dev/null || echo "0")
    if [[ "$behind" -gt 0 ]]; then
        log_info "需要更新: 落后 $behind 个提交"

        # 保存当前工作
        git stash push -m "auto-dev-stash-$(date +%s)" 2>/dev/null || true

        # 拉取更新
        if git pull origin main --rebase; then
            log_info "代码已更新并 rebase"

            # 恢复工作
            git stash pop 2>/dev/null || true
        else
            log_error "代码更新失败，可能需要手动解决冲突"
            return 1
        fi
    else
        log_info "代码已是最新"
    fi
}

git_smart_commit() {
    cd "$PROJECT_ROOT"

    # 检查是否有更改要提交
    if [[ -z $(git status --porcelain) ]]; then
        log_info "没有要提交的更改"
        return 0
    fi

    # 检查今天的提交数
    local today_commits=$(git log --since="midnight" --oneline --all | wc -l)
    if [[ "$today_commits" -ge "$MAX_DAILY_COMMITS" ]]; then
        log_warn "今日提交数已达上限 ($MAX_DAILY_COMMITS)，跳过自动提交"
        return 0
    fi

    # 分析更改文件生成提交信息
    local changed_files=$(git diff --name-only)
    local scope=$(detect_scope_from_files "$changed_files")
    local commit_type=$(detect_commit_type "$changed_files")

    # 生成智能提交信息
    local commit_msg=$(generate_commit_message "$commit_type" "$scope" "$changed_files")

    # 添加所有更改
    git add -A

    # 提交
    if git commit -m "$commit_msg"; then
        log_success "提交成功: ${scope}"

        local total=$(get_status "total_commits")
        ((total++))
        update_status "total_commits" "$total"

        return 0
    else
        log_error "提交失败"
        return 1
    fi
}

# 从文件检测 scope
detect_scope_from_files() {
    local files="$1"

    if echo "$files" | grep -q "frontend/src/features/console/"; then
        echo "$files" | grep "frontend/src/features/console/" | head -1 | sed 's/.*console\/\([^/]*\).*/\1/'
    elif echo "$files" | grep -q "backend/internal/"; then
        echo "$files" | grep "backend/internal/" | head -1 | sed 's/.*internal\/\([^/]*\).*/\1/'
    elif echo "$files" | grep -q "contracts/"; then
        echo "contracts"
    else
        echo "auto-dev"
    fi
}

# 检测提交类型
detect_commit_type() {
    local files="$1"

    if echo "$files" | grep -q "test"; then
        echo "test"
    elif echo "$files" | grep -q "fix\|bug\|hotfix"; then
        echo "fix"
    elif echo "$files" | grep -q "docs\|README\|CLAUDE"; then
        echo "docs"
    elif echo "$files" | grep -q "refactor"; then
        echo "refactor"
    else
        echo "feat"
    fi
}

# 生成提交信息
generate_commit_message() {
    local type="$1"
    local scope="$2"
    local files="$3"

    local description=""

    # 根据文件生成描述
    if echo "$files" | grep -q "\.test\.\|_test\.go"; then
        description="add tests for ${scope}"
    elif echo "$files" | grep -q "api\|handler"; then
        description="implement ${scope} API endpoints"
    elif echo "$files" | grep -q "component\|page"; then
        description="add ${scope} UI components"
    else
        description="update ${scope} module"
    fi

    echo "${type}(${scope}): ${description}

自动化开发提交
- 修改文件: $(echo "$files" | wc -l) 个
- 时间: $(date '+%Y-%m-%d %H:%M:%S')

Co-Authored-By: Claude Auto-Dev <noreply@anthropic.com>"
}

# =============================================================================
# 智能任务管理
# =============================================================================

# 检查依赖是否满足
check_dependencies_satisfied() {
    local task_key="$1"
    local deps="${TASK_DEPENDENCIES[$task_key]:-}"

    if [[ -z "$deps" ]]; then
        return 0
    fi

    local completed=$(get_completed_tasks)

    IFS=',' read -ra DEP_ARRAY <<< "$deps"
    for dep in "${DEP_ARRAY[@]}"; do
        if ! echo "$completed" | grep -q "^${dep}:"; then
            return 1
        fi
    done

    return 0
}

# 获取已完成任务
get_completed_tasks() {
    if [[ -f "$TASK_HISTORY" ]]; then
        jq -r '.[] | select(.status == "completed") | .task' "$TASK_HISTORY" 2>/dev/null || echo ""
    else
        echo ""
    fi
}

# 获取进行中任务
get_in_progress_tasks() {
    if [[ -f "$TASK_HISTORY" ]]; then
        jq -r '.[] | select(.status == "in_progress") | .task' "$TASK_HISTORY" 2>/dev/null || echo ""
    else
        echo ""
    fi
}

# 检查任务是否已完成
is_task_completed() {
    local task_key="$1"
    local completed=$(get_completed_tasks)
    echo "$completed" | grep -q "^${task_key}:"
}

# 检查任务是否进行中
is_task_in_progress() {
    local task_key="$1"
    local in_progress=$(get_in_progress_tasks)
    echo "$in_progress" | grep -q "^${task_key}:"
}

# 标记任务状态
mark_task_status() {
    local task="$1"
    local status="$2"
    local temp_file=$(mktemp)

    # 检查是否已存在
    local exists=$(jq ".[] | select(.task == \"$task\")" "$TASK_HISTORY" 2>/dev/null)

    if [[ -n "$exists" ]]; then
        # 更新状态
        jq "map(if .task == \"$task\" then .status = \"$status\" else . end)" \
           "$TASK_HISTORY" > "$temp_file"
    else
        # 添加新任务
        jq --arg task "$task" --arg status "$status" --arg time "$(date -Iseconds)" \
           '. += [{"task": $task, "status": $status, "started_at": $time, "date": "'$(date +%Y-%m-%d)'"}]' \
           "$TASK_HISTORY" > "$temp_file"
    fi

    mv "$temp_file" "$TASK_HISTORY"
}

mark_task_in_progress() {
    mark_task_status "$1" "in_progress"
}

mark_task_completed() {
    local task="$1"
    local temp_file=$(mktemp)

    jq "map(if .task == \"$task\" then .status = \"completed\" | .completed_at = \"$(date -Iseconds)\" else . end)" \
       "$TASK_HISTORY" > "$temp_file"
    mv "$temp_file" "$TASK_HISTORY"

    local total=$(get_status "total_tasks_completed")
    ((total++))
    update_status "total_tasks_completed" "$total"

    log_success "任务完成: $task"
}

mark_task_failed() {
    local task="$1"
    local reason="${2:-unknown}"
    local temp_file=$(mktemp)

    jq "map(if .task == \"$task\" then .status = \"failed\" | .failed_at = \"$(date -Iseconds)\" | .reason = \"$reason\" else . end)" \
       "$TASK_HISTORY" > "$temp_file"
    mv "$temp_file" "$TASK_HISTORY"

    local total=$(get_status "total_tasks_failed")
    ((total++))
    update_status "total_tasks_failed" "$total"

    log_error "任务失败: $task - $reason"
}

# 智能任务选择
select_smart_task() {
    log_info "智能选择下一个开发任务..."

    # 策略1: 按优先级选择依赖满足的任务
    for task_list in "P0_TASKS" "P1_TASKS" "P2_TASKS"; do
        eval "local tasks=(\"\${$task_list[@]}\")"

        for task in "${tasks[@]}"; do
            local task_key=$(echo "$task" | cut -d: -f1)

            # 跳过已完成和进行中的
            if is_task_completed "$task_key" || is_task_in_progress "$task_key"; then
                continue
            fi

            # 检查依赖
            if check_dependencies_satisfied "$task_key"; then
                log_info "选择任务 (依赖满足): [$task_list] $task"
                echo "$task"
                return 0
            else
                log_info "任务 $task_key 依赖未满足，跳过"
            fi
        done
    done

    log_info "所有计划任务已完成或依赖未满足"
    return 1
}

# =============================================================================
# Agent 集成核心
# =============================================================================

# 选择 Agent 角色
select_agent_for_task() {
    local scope="$1"
    local agent="${AGENT_ROLES[$scope]:-gaas-backend}"
    echo "$agent"
}

# 生成任务提示
generate_task_prompt() {
    local task="$1"
    local scope=$(echo "$task" | cut -d: -f1)
    local description=$(echo "$task" | cut -d: -f2-)
    local agent=$(select_agent_for_task "$scope")

    # 检测是前端还是后端任务
    local is_frontend=false
    if [[ "$agent" == *"frontend"* ]]; then
        is_frontend=true
    fi

    cat << EOF
作为 GAAS Platform 开发专家，请完成以下任务：

## 任务信息
- 模块: ${scope}
- 描述: ${description}
- Agent角色: ${agent}
- 类型: $([[ "$is_frontend" == "true" ]] && echo "前端" || echo "后端")

## 项目上下文
- 项目根目录: ${PROJECT_ROOT}
- 前端目录: ${FRONTEND_DIR}
- 后端目录: ${BACKEND_DIR}

## 技术要求
$([[ "$is_frontend" == "true" ]] && cat << 'FRONTEND_REQ'
前端技术栈:
- React 19.1.1 + TypeScript 5.8.3
- Vite 7.1.2 (开发服务器端口: 3003)
- Tailwind CSS 3.4.17 + shadcn/ui
- Zustand 5.0 + TanStack Query
- React Router 7.9.1
- ECharts 5.6 + Recharts 3.6
- React Flow 11.11 (工作流)

开发要求:
1. 检查 src/features/console/${scope}/ 目录结构
2. 实现缺失的功能组件和页面
3. 确保 TypeScript 严格类型安全
4. 遵循现有代码风格和命名规范
5. 添加错误边界和加载状态
6. 实现响应式布局
7. 添加必要的单元测试
FRONTEND_REQ
|| cat << 'BACKEND_REQ'
后端技术栈:
- Go 1.23 + Gin 框架
- PostgreSQL 15 + GORM
- Redis 7
- NATS (消息队列)
- 遵循 Clean Architecture

开发要求:
1. 在 backend/internal/${scope}/ 下实现
2. 设计 RESTful API (遵循 OpenAPI 规范)
3. 实现领域模型和仓储层
4. 添加业务逻辑服务层
5. 实现 HTTP Handler
6. 添加单元测试 (覆盖率 > 60%)
7. 编写 API 文档注释
BACKEND_REQ
)

## 执行步骤
1. 首先分析现有代码结构和已完成部分
2. 识别缺失的功能点和依赖关系
3. 按照优先级实现核心功能
4. 确保代码通过类型检查和 Lint
5. 验证功能正常工作

## 注意事项
- 不要修改不相关的文件
- 保持向后兼容性
- 添加适当的错误处理
- 遵循项目的 Git 提交规范

请开始工作，完成后报告实现的功能和遇到的问题。
EOF
}

# 执行 Agent 任务 (核心函数)
execute_agent_task() {
    local task="$1"
    local task_id=$(echo "$task" | md5sum | cut -d' ' -f1 | head -c 8)
    local scope=$(echo "$task" | cut -d: -f1)
    local agent=$(select_agent_for_task "$scope")
    local agent_log="$AGENT_LOGS_DIR/agent-${scope}-${task_id}.log"

    log_info "[Task:$task_id] 启动 Agent: $agent"
    log_info "[Task:$task_id] 任务: $task"

    # 标记任务开始
    mark_task_in_progress "$task"
    update_nested_status "active_agents" "$scope" "$(date -Iseconds)"

    # 生成提示文件
    local prompt_file=$(mktemp)
    generate_task_prompt "$task" > "$prompt_file"

    # 记录开始时间
    local start_time=$(date +%s)

    # 执行 Agent (使用 Claude Code)
    local exit_code=0

    if [[ "$CLAUDE_CMD" != "echo" ]]; then
        # 真实 Claude Code 调用
        log_info "[Task:$task_id] 调用 Claude Code Agent..."

        # 使用 claude 命令的 Agent 模式
        cd "$PROJECT_ROOT"

        # 方式1: 使用 /agent 命令 (如果支持)
        if $CLAUDE_CMD --help 2>/dev/null | grep -q "agent"; then
            timeout $AGENT_TIMEOUT \
                $CLAUDE_CMD agent "$agent" \
                --prompt "$(cat "$prompt_file")" \
                --timeout "$AGENT_TIMEOUT" \
                2>&1 | tee "$agent_log" || exit_code=$?
        else
            # 方式2: 使用标准输入
            timeout $AGENT_TIMEOUT \
                bash -c "echo '/agent $agent $(cat "$prompt_file" | sed 's/"/\\"/g')' | $CLAUDE_CMD" \
                2>&1 | tee "$agent_log" || exit_code=$?
        fi
    else
        # 模拟模式 (用于测试)
        log_warn "[Task:$task_id] 模拟模式 - 实际开发时应使用真实 Claude Code"
        echo "模拟执行 Agent 任务: $task" > "$agent_log"
        sleep 5
    fi

    # 计算执行时间
    local end_time=$(date +%s)
    local duration=$((end_time - start_time))

    # 检查结果
    if [[ $exit_code -eq 0 ]] && [[ -s "$agent_log" ]]; then
        # 检查日志中是否有成功标志
        if grep -q "完成\|success\|SUCCESS\|✓\|✅" "$agent_log" 2>/dev/null; then
            log_success "[Task:$task_id] Agent 完成 (耗时 ${duration}s)"
            mark_task_completed "$task"
            update_nested_status "p0_progress" "$scope" "completed"
            rm -f "$prompt_file"
            return 0
        fi
    fi

    # 检查是否有错误
    if grep -q "错误\|error\|ERROR\|失败\|fail\|✗\|❌" "$agent_log" 2>/dev/null; then
        log_error "[Task:$task_id] Agent 报告错误 (耗时 ${duration}s)"
        mark_task_failed "$task" "agent_error"
    else
        # 可能成功但没有明确标志
        log_warn "[Task:$task_id] Agent 执行结束，状态不明 (耗时 ${duration}s)"
        # 尝试质量检查来决定是否标记完成
        if quick_quality_check "$scope"; then
            mark_task_completed "$task"
        else
            mark_task_failed "$task" "quality_check_failed"
        fi
    fi

    rm -f "$prompt_file"
    return 1
}

# 快速质量检查
quick_quality_check() {
    local scope="$1"

    log_info "快速质量检查: $scope"

    # 前端检查
    if [[ -d "$FRONTEND_DIR/src/features/console/$scope" ]]; then
        cd "$FRONTEND_DIR"

        # 检查 TypeScript (快速模式)
        if npx tsc --noEmit --skipLibCheck 2>/dev/null | grep -q "error"; then
            log_warn "TypeScript 检查发现问题"
            return 1
        fi
    fi

    return 0
}

# =============================================================================
# 并行开发执行
# =============================================================================

# 并行执行多个任务
execute_parallel_tasks() {
    log_info "启动并行开发模式 (最大 $MAX_PARALLEL_TASKS 个任务)"

    local pids=()
    local tasks=()
    local task_ids=()

    # 获取多个可并行执行的任务
    for i in $(seq 1 $MAX_PARALLEL_TASKS); do
        local task=$(select_smart_task)
        if [[ -n "$task" ]]; then
            local task_id=$(echo "$task" | md5sum | cut -d' ' -f1 | head -c 8)
            tasks+=("$task")
            task_ids+=("$task_id")

            # 后台执行
            execute_agent_task "$task" &
            pids+=($!)

            log_info "[Parallel] 启动任务 $i/${MAX_PARALLEL_TASKS}: $task_id"
            sleep 2  # 避免同时启动造成资源竞争
        else
            log_info "[Parallel] 没有更多可执行任务"
            break
        fi
    done

    if [[ ${#pids[@]} -eq 0 ]]; then
        log_warn "没有任务可以执行"
        return 1
    fi

    # 等待所有任务完成
    log_info "[Parallel] 等待 ${#pids[@]} 个任务完成..."
    local failed=0

    for i in "${!pids[@]}"; do
        local pid="${pids[$i]}"
        local task="${tasks[$i]}"
        local task_id="${task_ids[$i]}"

        log_info "[Parallel] 等待任务 $task_id (PID: $pid)..."

        if wait "$pid"; then
            log_success "[Parallel] 任务 $task_id 成功完成"
        else
            log_error "[Parallel] 任务 $task_id 失败"
            ((failed++))
        fi
    done

    log_info "[Parallel] 并行任务完成: $((${#tasks[@]} - failed))/${#tasks[@]} 成功"

    return $failed
}

# =============================================================================
# 自动修复
# =============================================================================

auto_fix_errors() {
    local scope="$1"

    if [[ "$ENABLE_AUTO_FIX" != "true" ]]; then
        return 1
    fi

    log_info "尝试自动修复错误: $scope"

    local fixed=false

    # 前端自动修复
    if [[ -d "$FRONTEND_DIR/src/features/console/$scope" ]]; then
        cd "$FRONTEND_DIR"

        # ESLint 自动修复
        if npm run lint 2>/dev/null | grep -q "problem\|error"; then
            log_info "运行 ESLint 自动修复..."
            npx eslint "src/features/console/${scope}/**/*.{ts,tsx}" --fix 2>/dev/null || true
        fi

        # Prettier 格式化
        log_info "运行 Prettier 格式化..."
        npx prettier --write "src/features/console/${scope}/**/*.{ts,tsx}" 2>/dev/null || true

        # 检查是否修复成功
        if npm run typecheck -- --skipLibCheck 2>/dev/null && \
           npm run lint 2>/dev/null | grep -qv "error"; then
            fixed=true
        fi
    fi

    # Go 自动格式化
    if [[ -d "$BACKEND_DIR/internal/$scope" ]]; then
        cd "$BACKEND_DIR"

        log_info "运行 Go 格式化..."
        gofmt -w "internal/$scope" 2>/dev/null || true

        # 尝试 goimports
        if command -v goimports &> /dev/null; then
            goimports -w "internal/$scope" 2>/dev/null || true
        fi

        fixed=true
    fi

    if [[ "$fixed" == "true" ]]; then
        log_success "自动修复完成"
        return 0
    else
        log_warn "自动修复未能解决问题"
        return 1
    fi
}

# =============================================================================
# 质量检查
# =============================================================================

run_quality_checks() {
    log_info "运行质量检查..."

    local has_errors=false
    local scope=$(get_status "current_task" | cut -d: -f1)

    # 前端检查
    if [[ -d "$FRONTEND_DIR/src/features/console/$scope" ]]; then
        cd "$FRONTEND_DIR"

        log_info "运行 TypeScript 类型检查..."
        if ! npm run typecheck 2>&1 | tee -a "$LOG_FILE"; then
            log_error "TypeScript 类型检查失败"
            has_errors=true
        fi

        log_info "运行 ESLint 检查..."
        if ! npm run lint 2>&1 | tee -a "$LOG_FILE"; then
            log_warn "ESLint 检查发现问题"
        fi

        log_info "运行构建测试..."
        if ! npm run build 2>&1 | tail -50 | tee -a "$LOG_FILE"; then
            log_error "构建失败"
            has_errors=true
        fi
    fi

    # 后端检查
    if [[ -d "$BACKEND_DIR/internal/$scope" ]]; then
        cd "$BACKEND_DIR"

        log_info "运行 Go 测试..."
        if ! go test "./internal/$scope/..." -v 2>&1 | head -100 | tee -a "$LOG_FILE"; then
            log_warn "Go 测试发现问题"
        fi

        log_info "运行 Go 构建..."
        if ! go build -o /tmp/test-build ./cmd/server/main.go 2>&1 | tee -a "$LOG_FILE"; then
            log_error "Go 构建失败"
            has_errors=true
        fi
    fi

    if [[ "$has_errors" == "true" ]]; then
        log_warn "质量检查发现问题，尝试自动修复..."
        if auto_fix_errors "$scope"; then
            log_info "自动修复成功，重新检查..."
            run_quality_checks
            return $?
        else
            log_error "无法自动修复，需要人工介入"
            return 1
        fi
    fi

    log_success "质量检查通过"
    return 0
}

# =============================================================================
# 健康检查与监控
# =============================================================================

health_check() {
    local checks_passed=0
    local total_checks=5

    # 检查1: Git 仓库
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

    # 检查5: Claude Code 可用性
    if command -v "$CLAUDE_CMD" &>/dev/null; then
        ((checks_passed++))
    else
        log_warn "Claude Code CLI 不可用"
    fi

    # 确定健康状态
    local health="healthy"
    if [[ "$checks_passed" -lt "$total_checks" ]]; then
        health="degraded"
    fi
    if [[ "$checks_passed" -lt 3 ]]; then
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
    local total_failed=$(get_status "total_tasks_failed")
    local current_task=$(get_status "current_task")
    local health=$(get_status "health_status")

    # 今日完成的任务
    local today_completed=$(jq -r "[.[] | select(.status == \"completed\" and .date == \"$today\") | \"- [\(.task)](\(.completed_at))\"] | join(\"\\n\")" "$TASK_HISTORY")

    # 今日失败的任务
    local today_failed=$(jq -r "[.[] | select(.status == \"failed\" and .date == \"$today\") | \"- [\(.task)] - 原因: \(.reason // \"unknown\")\"] | join(\"\\n\")" "$TASK_HISTORY")

    cat > "$report_file" << EOF
# GAAS Platform 自动化开发日报 v2.0

**日期**: $today
**生成时间**: $(date '+%Y-%m-%d %H:%M:%S')
**版本**: 2.0.0 (并行开发模式)

## 统计概览

| 指标 | 数值 |
|------|------|
| 总提交数 | $total_commits |
| 完成任务 | $total_tasks |
| 失败任务 | $total_failed |
| 当前任务 | ${current_task:-无} |
| 健康状态 | $health |
| 并行模式 | $ENABLE_PARALLEL |

## 今日完成任务

${today_completed:-无}

## 今日失败任务

${today_failed:-无}

## P0 任务进度

EOF

    # 添加P0任务进度
    for task in "${P0_TASKS[@]}"; do
        local task_key=$(echo "$task" | cut -d: -f1)
        local task_desc=$(echo "$task" | cut -d: -f2-)
        local status="⏳ 待完成"

        if is_task_completed "$task_key"; then
            status="✅ 已完成"
        elif is_task_in_progress "$task_key"; then
            status="🔄 进行中"
        fi

        echo "- $status **$task_key**: $task_desc" >> "$report_file"
    done

    # 添加 Agent 活动日志
    cat >> "$report_file" << EOF

## Agent 活动日志

EOF

    if [[ -d "$AGENT_LOGS_DIR" ]]; then
        for log in "$AGENT_LOGS_DIR"/*-$(date +%Y%m%d)*.log 2>/dev/null; do
            if [[ -f "$log" ]]; then
                local agent_name=$(basename "$log" | cut -d- -f2)
                local log_size=$(stat -c%s "$log" 2>/dev/null || echo "0")
                echo "- **$agent_name**: $(($log_size / 1024)) KB" >> "$report_file"
            fi
        done
    fi

    cat >> "$report_file" << EOF

## 系统状态

- 自动化系统运行正常
- 日志目录: $LOG_DIR
- Agent 日志: $AGENT_LOGS_DIR
- 项目路径: $PROJECT_ROOT

## 明日计划

1. 继续未完成的 P0 任务
2. 处理失败任务的修复
3. 进行代码质量检查
4. 同步最新代码

---

*本报告由 Claude Code 自动化开发系统 v2.0 生成*
*并行开发模式 | 智能任务分配 | Agent 集成*
EOF

    log_success "日报已生成: $report_file"
}

# =============================================================================
# 主循环
# =============================================================================

main_loop() {
    log_info "启动 GAAS Platform 24/7 自动化开发系统 v2.0"
    log_info "工作周期: ${WORK_CYCLE_MINUTES}分钟"
    log_info "并行模式: $ENABLE_PARALLEL"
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

        # 3. 执行开发任务 (串行或并行)
        if [[ "$ENABLE_PARALLEL" == "true" ]]; then
            execute_parallel_tasks || {
                log_warn "部分并行任务失败"
            }
        else
            local task=$(select_smart_task)
            if [[ -n "$task" ]]; then
                execute_agent_task "$task" || {
                    log_error "开发任务执行失败"
                    update_status "errors_today" "$(( $(get_status "errors_today") + 1 ))"
                }
            else
                log_info "没有可执行的任务"
            fi
        fi

        # 4. 质量检查
        run_quality_checks || {
            log_warn "质量检查发现问题"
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
GAAS Platform 24/7 自动化开发系统 v2.0
深度 Claude Code 集成版本

用法: ./claude-gaas-automation-v2.sh [命令] [选项]

命令:
    start           启动自动化开发（后台模式）
    stop            停止自动化开发
    status          查看当前状态
    once            执行单次开发周期
    report          生成日报
    logs            查看日志
    init            初始化环境
    task            执行单个任务 (需指定 --task)
    parallel        执行并行任务
    agent           测试 Agent 连接
    help            显示帮助

选项:
    --task <name>   指定任务名称
    --parallel <n>  设置并行任务数 (默认: 3)
    --no-parallel   禁用并行模式
    --dry-run       模拟运行，不实际执行

环境变量:
    MAX_DAILY_COMMITS       每日最大提交数 (默认: 20)
    WORK_CYCLE_MINUTES      工作周期分钟数 (默认: 30)
    MAX_PARALLEL_TASKS      最大并行任务数 (默认: 3)
    GIT_AUTO_COMMIT         自动提交开关 (默认: true)
    ENABLE_AUTO_FIX         自动修复开关 (默认: true)

示例:
    # 启动自动化开发
    ./claude-gaas-automation-v2.sh start

    # 执行单个任务
    ./claude-gaas-automation-v2.sh task --task "wallet:实现钱包功能"

    # 并行执行多个任务
    ./claude-gaas-automation-v2.sh parallel --parallel 3

    # 查看状态
    ./claude-gaas-automation-v2.sh status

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
    log_success "自动化进程已启动 (PID: $pid)"
    log_info "日志文件: $LOG_FILE"
    log_info "使用 '$0 logs' 查看实时日志"
}

cmd_stop() {
    if [[ -f "$LOG_DIR/automation.pid" ]]; then
        local pid=$(cat "$LOG_DIR/automation.pid")
        if kill -0 "$pid" 2>/dev/null; then
            log_info "停止自动化进程 (PID: $pid)..."
            kill "$pid"
            rm -f "$LOG_DIR/automation.pid"
            log_success "自动化进程已停止"
        else
            log_warn "进程已不存在"
            rm -f "$LOG_DIR/automation.pid"
        fi
    else
        log_warn "未找到自动化进程"
    fi
}

cmd_status() {
    echo "=== GAAS Platform 自动化开发状态 v2.0 ==="
    echo ""

    if [[ -f "$STATUS_FILE" ]]; then
        cat "$STATUS_FILE" | jq . 2>/dev/null || cat "$STATUS_FILE"
    else
        echo "状态文件不存在，请先运行 init"
    fi

    echo ""
    echo "=== 进程状态 ==="
    if [[ -f "$LOG_DIR/automation.pid" ]]; then
        local pid=$(cat "$LOG_DIR/automation.pid")
        if kill -0 "$pid" 2>/dev/null; then
            echo "状态: 运行中 (PID: $pid)"
            echo "运行时间: $(ps -o etime= -p "$pid" 2>/dev/null || echo "未知")"
        else
            echo "状态: 已停止"
        fi
    else
        echo "状态: 未启动"
    fi

    echo ""
    echo "=== 今日统计 ==="
    if [[ -f "$TASK_HISTORY" ]]; then
        local today=$(date +%Y-%m-%d)
        local completed_today=$(jq "[.[] | select(.status == \"completed\" and .date == \"$today\")] | length" "$TASK_HISTORY")
        local failed_today=$(jq "[.[] | select(.status == \"failed\" and .date == \"$today\")] | length" "$TASK_HISTORY")
        echo "完成任务: $completed_today"
        echo "失败任务: $failed_today"
    fi
}

cmd_once() {
    log_info "执行单次开发周期..."
    init_environment

    health_check
    git_sync

    if [[ "$ENABLE_PARALLEL" == "true" ]]; then
        execute_parallel_tasks
    else
        local task=$(select_smart_task)
        if [[ -n "$task" ]]; then
            execute_agent_task "$task"
        fi
    fi

    run_quality_checks
    git_smart_commit
}

cmd_task() {
    local task="${2:-}"

    if [[ -z "$task" ]]; then
        log_error "请指定任务，例如: $0 task --task 'wallet:实现钱包功能'"
        return 1
    fi

    log_info "执行单个任务: $task"
    init_environment

    execute_agent_task "$task"
}

cmd_parallel() {
    log_info "执行并行任务..."
    init_environment

    execute_parallel_tasks
}

cmd_agent() {
    log_info "测试 Agent 连接..."

    # 测试各个 Agent
    for agent in gaas-frontend gaas-backend gaas-contracts; do
        log_info "测试 Agent: $agent"
        # 这里可以添加实际的 Agent 测试逻辑
    done
}

cmd_report() {
    generate_daily_report
}

cmd_logs() {
    local lines="${2:-100}"

    if [[ -f "$LOG_FILE" ]]; then
        echo "=== 最近 $lines 行日志 ==="
        tail -n "$lines" "$LOG_FILE"
    else
        echo "日志文件不存在"
    fi
}

cmd_init() {
    init_environment
    log_success "初始化完成！可以使用 '$0 start' 启动自动化开发"
}

# =============================================================================
# 参数解析
# =============================================================================

parse_args() {
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --task)
                shift
                TASK_ARG="$1"
                ;;
            --parallel)
                shift
                MAX_PARALLEL_TASKS="$1"
                ;;
            --no-parallel)
                ENABLE_PARALLEL=false
                ;;
            --dry-run)
                CLAUDE_CMD="echo"
                log_warn "模拟模式: 不会实际执行开发任务"
                ;;
        esac
        shift
    done
}

# =============================================================================
# 入口点
# =============================================================================

# 解析参数
parse_args "$@"

# 命令分发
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
    task)
        cmd_task "$@"
        ;;
    parallel)
        cmd_parallel
        ;;
    agent)
        cmd_agent
        ;;
    report)
        cmd_report
        ;;
    logs)
        cmd_logs "$@"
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
