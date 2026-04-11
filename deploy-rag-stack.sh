#!/bin/bash
# deploy-rag-stack.sh - 一键部署 RAG 技术栈

set -e

echo "🚀 Deploying RAG Stack (Weaviate + Neo4j)..."

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 创建命名空间
echo -e "${YELLOW}📦 Creating namespace...${NC}"
kubectl create namespace gaas --dry-run=client -o yaml | kubectl apply -f -

# 部署 Weaviate
echo -e "${YELLOW}📦 Deploying Weaviate...${NC}"
kubectl apply -f k8s/weaviate-deployment.yaml

# 等待 Weaviate 就绪
echo -e "${YELLOW}⏳ Waiting for Weaviate to be ready...${NC}"
kubectl wait --for=condition=ready pod -l app=weaviate -n gaas --timeout=300s

# 验证 Weaviate
echo -e "${YELLOW}✅ Verifying Weaviate...${NC}"
kubectl exec -n gaas deployment/weaviate -- curl -s http://localhost:8080/v1/.well-known/ready

# 部署 Neo4j
echo -e "${YELLOW}📦 Deploying Neo4j...${NC}"
kubectl apply -f k8s/neo4j-deployment.yaml

# 等待 Neo4j 就绪
echo -e "${YELLOW}⏳ Waiting for Neo4j to be ready...${NC}"
kubectl wait --for=condition=ready pod -l app=neo4j -n gaas --timeout=300s

# 验证 Neo4j
echo -e "${YELLOW}✅ Verifying Neo4j...${NC}"
kubectl exec -n gaas deployment/neo4j -- cypher-shell -u neo4j -p $(kubectl get secret neo4j-secrets -n gaas -o jsonpath='{.data.auth}' | base64 -d | cut -d'/' -f2) "RETURN 'Neo4j is ready' AS status"

# 显示部署状态
echo -e "${GREEN}🎉 RAG Stack deployed successfully!${NC}"
echo ""
echo -e "${GREEN}📝 Connection Info:${NC}"
echo "  Weaviate HTTP: http://weaviate.gaas.svc.cluster.local:8080"
echo "  Weaviate gRPC: weaviate.gaas.svc.cluster.local:50051"
echo "  Neo4j HTTP:    http://neo4j.gaas.svc.cluster.local:7474"
echo "  Neo4j Bolt:    bolt://neo4j.gaas.svc.cluster.local:7687"
echo ""
echo -e "${GREEN}📊 Pod Status:${NC}"
kubectl get pods -n gaas | grep -E "NAME|weaviate|neo4j"
echo ""
echo -e "${GREEN}💾 Storage:${NC}"
kubectl get pvc -n gaas
echo ""
echo -e "${YELLOW}💡 Next Steps:${NC}"
echo "  1. Update backend config with connection URLs"
echo "  2. Run: kubectl port-forward -n gaas svc/weaviate 8080:8080"
echo "  3. Run: kubectl port-forward -n gaas svc/neo4j 7474:7474 7687:7687"
echo "  4. Access Neo4j Browser: http://localhost:7474"
