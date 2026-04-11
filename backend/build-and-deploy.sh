#!/bin/bash
# Complete build and deploy pipeline

set -e

VERSION="1.1.0-grpc"

echo "========================================="
echo "GAAS Platform - Build and Deploy"
echo "Version: $VERSION"
echo "========================================="

echo ""
echo "Step 1: Building Go binaries (static)..."
./build-static-and-push.sh

echo ""
echo "Step 2: Deploying to K8S..."
./deploy-to-k8s.sh

echo ""
echo "========================================="
echo "Build and Deploy Complete!"
echo "Version: $VERSION"
echo "========================================="
