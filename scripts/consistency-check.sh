#!/bin/bash
# GAAS Platform Consistency Check Script
# This script checks if the codebase matches the design documents

cd /home/anzhe/gaas-platform

echo "=== GAAS Platform Consistency Check ==="
echo "Time: $(date)"
echo ""

# 1. Check backend compilation
echo "1. Checking Backend Compilation..."
cd backend
if go build ./cmd/server > /dev/null 2>&1; then
    echo "   ✅ Backend compiles successfully"
else
    echo "   ❌ Backend compilation failed"
    go build ./cmd/server 2>&1 | grep "^#" | head -5
fi

# 2. Check pkg tests
echo ""
echo "2. Running PKG Tests..."
if go test ./pkg/... > /dev/null 2>&1; then
    echo "   ✅ All PKG tests pass"
else
    echo "   ❌ Some PKG tests failed"
fi

# 3. Check admin backend API implementation
echo ""
echo "3. Checking Admin Backend API..."
ADMIN_FILES=$(find internal/admin -name "*.go" -not -name "*_test.go" | wc -l)
if [ $ADMIN_FILES -gt 1 ]; then
    echo "   ✅ Admin module has Go files ($ADMIN_FILES files)"
    # Check if handlers exist
    if grep -q "func.*Handler" internal/admin/*.go 2>/dev/null; then
        echo "   ✅ Admin handlers implemented"
    else
        echo "   ⚠️  Admin handlers may be incomplete"
    fi
else
    echo "   ❌ Admin module needs implementation"
fi

# 4. Check frontend build
echo ""
echo "4. Checking Frontend..."
cd ../frontend
if [ -f "package.json" ]; then
    echo "   ✅ Frontend package.json exists"
    if npm run typecheck > /dev/null 2>&1; then
        echo "   ✅ Frontend TypeScript compiles"
    else
        echo "   ⚠️  Frontend has TypeScript errors"
    fi
else
    echo "   ❌ Frontend package.json missing"
fi

# 5. Check documentation consistency
echo ""
echo "5. Checking Documentation..."
cd ..
DOC_COUNT=$(find docs -name "*.md" 2>/dev/null | wc -l)
echo "   📄 Documentation files: $DOC_COUNT"

# Check if CLAUDE.md files exist in key modules
KEY_MODULES=("backend/internal/auth" "backend/internal/token" "backend/internal/marketplace" "backend/internal/miner")
for module in "${KEY_MODULES[@]}"; do
    if [ -f "$module/CLAUDE.md" ]; then
        echo "   ✅ $module/CLAUDE.md exists"
    else
        echo "   ⚠️  $module/CLAUDE.md missing"
    fi
done

echo ""
echo "=== Check Complete ==="
echo ""
