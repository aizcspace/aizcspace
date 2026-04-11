#!/bin/bash

# 测试 Keycloak 直接认证

KEYCLOAK_URL="http://keycloak.gaas-platform.svc.cluster.local:8080"
REALM="gaas-platform"
CLIENT_ID="gaas-backend"
CLIENT_SECRET="gaas-backend-secret"

# 测试用户
USERNAME="admin@aizcspace.com"
PASSWORD="49483041aA!a"

echo "=== Testing Keycloak Direct Access Grant ==="
echo "URL: ${KEYCLOAK_URL}/realms/${REALM}/protocol/openid-connect/token"
echo "Client ID: ${CLIENT_ID}"
echo "Username: ${USERNAME}"
echo ""

# 使用 curl 测试认证
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST \
  "${KEYCLOAK_URL}/realms/${REALM}/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=password" \
  -d "client_id=${CLIENT_ID}" \
  -d "client_secret=${CLIENT_SECRET}" \
  -d "username=${USERNAME}" \
  -d "password=${PASSWORD}")

HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

echo "HTTP Code: ${HTTP_CODE}"
echo "Response:"
echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
