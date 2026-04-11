#!/bin/bash
cd /home/anzhe/gaas-platform

# 修复前端TypeScript错误
cd frontend
npm run typecheck 2>&1 | grep "error TS" | head -10
# 尝试自动修复明显的语法错误
