#!/bin/bash
# Start GAAS Platform Gateway for testing

export USER_SERVICE_URL="http://localhost:8081"
export MARKETPLACE_SERVICE_URL="http://localhost:8082"
export MODELMARKET_SERVICE_URL="http://localhost:8085"
export MINER_SERVICE_URL="http://localhost:8083"
export WORKFLOW_SERVICE_URL="http://localhost:8084"
export TOKEN_SERVICE_URL="http://localhost:8086"
export PORT="8051"
export GIN_MODE="release"

# Kill existing gateway
pkill -f "gaas-gateway" 2>/dev/null || true
sleep 1

# Start gateway
/tmp/gaas-gateway &
sleep 2

echo "Gateway started on port 8051"
echo "Testing health endpoint..."
curl -s http://localhost:8051/health
echo ""
