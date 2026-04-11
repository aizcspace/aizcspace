#!/bin/bash
# Generate Go code from proto files

set -e

cd "$(dirname "$0")"

PROTO_DIR="api/proto"
OUT_DIR="api/proto"

SERVICES=(
  "admin"
  "billing"
  "marketplace"
  "miner"
  "project"
  "token"
  "user"
  "workflow"
  "workspace"
  "knowledge"
)

echo "Generating Go code from proto files..."

for service in "${SERVICES[@]}"; do
  echo "Generating ${service}.proto..."

  # Create output directory
  mkdir -p "${OUT_DIR}/${service}pb"

  protoc \
    --proto_path="${PROTO_DIR}" \
    --go_out="${OUT_DIR}/${service}pb" \
    --go_opt=paths=source_relative \
    --go-grpc_out="${OUT_DIR}/${service}pb" \
    --go-grpc_opt=paths=source_relative \
    "${PROTO_DIR}/${service}.proto"

done

echo "All proto files generated successfully!"
