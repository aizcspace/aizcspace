#!/bin/bash
# OpenClaw Multi-Agent System Launcher
# GAAS Platform - Self-Discovery, Self-Healing, Continuous Evolution

set -e

WORKSPACE="/home/anzhe/gaas-platform"
LOG_DIR="$WORKSPACE/.openclaw/logs"
AGENT_CONFIG="$WORKSPACE/.openclaw/multi-agent.json"
PID_DIR="$WORKSPACE/.openclaw/pids"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging
log() {
    echo -e "${BLUE}[$(date '+%Y-%m-%d %H:%M:%S')]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[$(date '+%Y-%m-%d %H:%M:%S')] ✓${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[$(date '+%Y-%m-%d %H:%M:%S')] ⚠${NC} $1"
}

log_error() {
    echo -e "${RED}[$(date '+%Y-%m-%d %H:%M:%S')] ✗${NC} $1"
}

# Initialize directories
init() {
    mkdir -p "$LOG_DIR"
    mkdir -p "$PID_DIR"
    log_success "Multi-Agent system initialized"
}

# Self-Discovery Agent
discovery_agent() {
    local log_file="$LOG_DIR/discovery-$(date +%Y%m%d-%H%M%S).log"
    
    log "🔍 Discovery Agent: Scanning system..."
    
    # Scan backend modules
    echo "=== Backend Modules ===" >> "$log_file"
    find "$WORKSPACE/backend/internal" -maxdepth 1 -type d | sort >> "$log_file"
    
    # Scan frontend modules
    echo "" >> "$log_file"
    echo "=== Frontend Features ===" >> "$log_file"
    find "$WORKSPACE/frontend/src/features" -maxdepth 1 -type d | sort >> "$log_file"
    
    # Scan contracts
    echo "" >> "$log_file"
    echo "=== Smart Contracts ===" >> "$log_file"
    find "$WORKSPACE/contracts/sources" -name "*.move" | wc -l >> "$log_file"
    
    # Check for inconsistencies
    echo "" >> "$log_file"
    echo "=== Inconsistencies Check ===" >> "$log_file"
    
    # Check TypeScript strict mode
    if grep -q '"strict": false' "$WORKSPACE/frontend/tsconfig.json" 2>/dev/null; then
        echo "⚠️ TypeScript strict mode is OFF" >> "$log_file"
    fi
    
    # Check for missing CLAUDE.md
    find "$WORKSPACE/backend/internal" -type d -not -path "*/\.*" | while read dir; do
        if [ ! -f "$dir/CLAUDE.md" ] && [ ! -f "$dir/.claude/CLAUDE.md" ]; then
            echo "⚠️ Missing CLAUDE.md: $dir" >> "$log_file"
        fi
    done
    
    log_success "Discovery complete: $log_file"
    echo "$log_file"
}

# Self-Healing Agent
healer_agent() {
    local findings_file="$1"
    local log_file="$LOG_DIR/healer-$(date +%Y%m%d-%H%M%S).log"
    
    log "🔧 Healer Agent: Fixing issues..."
    
    if [ -f "$findings_file" ]; then
        # Fix TypeScript strict mode if needed
        if grep -q "TypeScript strict mode is OFF" "$findings_file"; then
            log_warn "TypeScript strict mode needs to be enabled (manual fix required)"
            echo "TypeScript strict mode - needs manual review" >> "$log_file"
        fi
        
        # Check build status
        cd "$WORKSPACE/backend"
        if go build ./cmd/server 2>/dev/null; then
            log_success "Backend build: OK"
            echo "✓ Backend build successful" >> "$log_file"
        else
            log_error "Backend build failed"
            echo "✗ Backend build failed" >> "$log_file"
        fi
        
        cd "$WORKSPACE/frontend"
        if npm run build 2>/dev/null | grep -q "error"; then
            log_error "Frontend build has errors"
            echo "✗ Frontend build errors" >> "$log_file"
        else
            log_success "Frontend build: OK"
            echo "✓ Frontend build successful" >> "$log_file"
        fi
    fi
    
    log_success "Healing complete: $log_file"
}

# Guardian Agent
guardian_agent() {
    local log_file="$LOG_DIR/guardian-$(date +%Y%m%d-%H%M%S).log"
    
    log "🛡️  Guardian Agent: Monitoring system health..."
    
    # Check disk space
    local disk_usage=$(df -h "$WORKSPACE" | awk 'NR==2 {print $5}' | sed 's/%//')
    if [ "$disk_usage" -gt 80 ]; then
        log_warn "Disk usage is at ${disk_usage}%"
        echo "⚠️ Disk usage: ${disk_usage}%" >> "$log_file"
    else
        echo "✓ Disk usage: ${disk_usage}%" >> "$log_file"
    fi
    
    # Check memory
    local mem_usage=$(free | grep Mem | awk '{printf "%.0f", $3/$2 * 100.0}')
    if [ "$mem_usage" -gt 90 ]; then
        log_warn "Memory usage is at ${mem_usage}%"
        echo "⚠️ Memory usage: ${mem_usage}%" >> "$log_file"
    else
        echo "✓ Memory usage: ${mem_usage}%" >> "$log_file"
    fi
    
    # Check OpenClaw status
    if openclaw status > /dev/null 2>&1; then
        log_success "OpenClaw: Running"
        echo "✓ OpenClaw status: OK" >> "$log_file"
    else
        log_error "OpenClaw: Not responding"
        echo "✗ OpenClaw status: FAIL" >> "$log_file"
    fi
    
    log_success "Guardian check complete: $log_file"
}

# Scribe Agent
scribe_agent() {
    local log_file="$LOG_DIR/scribe-$(date +%Y%m%d-%H%M%S).log"
    
    log "📝 Scribe Agent: Updating documentation..."
    
    # Update HEARTBEAT.md with current status
    local current_date=$(date '+%Y-%m-%d %H:%M')
    
    # Count modules
    local backend_modules=$(find "$WORKSPACE/backend/internal" -maxdepth 1 -type d | wc -l)
    local frontend_features=$(find "$WORKSPACE/frontend/src/features" -maxdepth 1 -type d | wc -l)
    local move_contracts=$(find "$WORKSPACE/contracts/sources" -name "*.move" | wc -l)
    
    cat >> "$WORKSPACE/HEARTBEAT.md" << EOF

## ${current_date} Multi-Agent Update
### System Status
- Backend modules: ${backend_modules}
- Frontend features: ${frontend_features}
- Move contracts: ${move_contracts}
- Last check: ${current_date}
EOF
    
    echo "✓ Updated HEARTBEAT.md" >> "$log_file"
    log_success "Documentation updated: $log_file"
}

# Run all agents
run_all() {
    log "🚀 Starting Multi-Agent System..."
    
    init
    
    # Run discovery
    local findings=$(discovery_agent)
    
    # Run healer with findings
    healer_agent "$findings"
    
    # Run guardian
    guardian_agent
    
    # Run scribe
    scribe_agent
    
    log_success "All agents completed successfully!"
}

# Run specific agent
run_agent() {
    case "$1" in
        discovery)
            discovery_agent
            ;;
        healer)
            healer_agent "$2"
            ;;
        guardian)
            guardian_agent
            ;;
        scribe)
            scribe_agent
            ;;
        *)
            echo "Unknown agent: $1"
            echo "Usage: $0 [discovery|healer|guardian|scribe|all]"
            exit 1
            ;;
    esac
}

# Main
case "${1:-all}" in
    all)
        run_all
        ;;
    discovery|healer|guardian|scribe)
        run_agent "$1" "$2"
        ;;
    *)
        echo "OpenClaw Multi-Agent System for GAAS Platform"
        echo ""
        echo "Usage: $0 [command]"
        echo ""
        echo "Commands:"
        echo "  all        Run all agents (default)"
        echo "  discovery  Run discovery agent only"
        echo "  healer     Run healer agent only"
        echo "  guardian   Run guardian agent only"
        echo "  scribe     Run scribe agent only"
        echo ""
        echo "Examples:"
        echo "  $0                    # Run all agents"
        echo "  $0 discovery          # Run discovery only"
        echo "  $0 healer findings.log # Run healer with findings"
        exit 0
        ;;
esac
