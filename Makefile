# GAAS Platform - 开发快捷命令
# 代码索引相关命令

.PHONY: index index-stats index-search index-update index-full index-nav help
.PHONY: ref ref-update ref-search ref-list ref-stats

# 默认目标
help:
	@echo "GAAS Platform 开发工具"
	@echo ""
	@echo "📁 代码索引命令:"
	@echo "  make index         - 显示索引菜单"
	@echo "  make index-update  - 更新代码索引"
	@echo "  make index-stats   - 显示索引统计"
	@echo "  make index-search  - 搜索代码 (需指定 SYMBOL)"
	@echo "  make index-full    - 使用完整索引搜索"
	@echo "  make index-nav     - 启动快速导航"
	@echo ""
	@echo "📚 参考项目命令:"
	@echo "  make ref           - 参考项目管理菜单"
	@echo "  make ref-update    - 更新参考项目索引"
	@echo "  make ref-search    - 搜索参考项目代码"
	@echo "  make ref-list      - 列出所有参考项目"
	@echo "  make ref-stats     - 显示参考项目统计"
	@echo ""
	@echo "示例:"
	@echo "  make index-search SYMBOL=GetBalance"
	@echo "  make ref-search SYMBOL=CreateChatCompletion REF=bifrost"

# 更新索引
index-update:
	@./.claude/index/update-index.sh

# 显示统计
index-stats:
	@./.claude/index/stats.sh

# 搜索代码
index-search:
	@if [ -z "$(SYMBOL)" ]; then \
		echo "❌ 请指定搜索符号: make index-search SYMBOL=YourSymbol"; \
		exit 1; \
	fi
	@if [ -n "$(LANG)" ]; then \
		./.claude/index/smart-search.sh -l $(LANG) '$(SYMBOL)'; \
	else \
		./.claude/index/smart-search.sh '$(SYMBOL)'; \
	fi

# 使用完整索引搜索
index-full:
	@if [ -z "$(SYMBOL)" ]; then \
		echo "❌ 请指定搜索符号: make index-full SYMBOL=YourSymbol"; \
		exit 1; \
	fi
	@./.claude/index/smart-search.sh --full '$(SYMBOL)'

# 快速导航
index-nav:
	@./.claude/index/quick-nav.sh

# 索引菜单
index:
	@echo "🔍 GAAS Platform 代码索引工具"
	@echo ""
	@echo "1. 更新索引"
	@echo "2. 查看统计"
	@echo "3. 搜索代码"
	@echo "4. 快速导航"
	@echo ""
	@read -p "请选择 (1-4): " choice; \
	case $$choice in \
		1) make index-update ;; \
		2) make index-stats ;; \
		3) read -p "输入搜索词: " symbol; make index-search SYMBOL=$$symbol ;; \
		4) make index-nav ;; \
		*) echo "无效选项" ;; \
	esac

# ───────────────────────────────────────────────
# 参考项目命令
# ───────────────────────────────────────────────

# 参考项目管理菜单
ref:
	@echo "📚 GAAS Platform 参考项目管理"
	@echo ""
	@echo "1. 更新参考项目索引"
	@echo "2. 搜索参考项目代码"
	@echo "3. 列出所有参考项目"
	@echo "4. 显示参考项目统计"
	@echo ""
	@read -p "请选择 (1-4): " choice; \
	case $$choice in \
		1) make ref-update ;; \
		2) read -p "输入搜索词: " symbol; \
		   read -p "输入项目名(可选): " project; \
		   make ref-search SYMBOL=$$symbol REF=$$project ;; \
		3) make ref-list ;; \
		4) make ref-stats ;; \
		*) echo "无效选项" ;; \
	esac

# 更新参考项目索引
ref-update:
	@./.claude/index/update-refs-index.sh

# 搜索参考项目代码
ref-search:
	@if [ -z "$(SYMBOL)" ]; then \
		echo "❌ 请指定搜索符号: make ref-search SYMBOL=YourSymbol [REF=project]"; \
		exit 1; \
	fi
	@./.claude/index/search-refs.sh '$(SYMBOL)' '$(REF)'

# 列出所有参考项目
ref-list:
	@./.claude/index/search-refs.sh --list

# 显示参考项目统计
ref-stats:
	@./.claude/index/search-refs.sh --stats
