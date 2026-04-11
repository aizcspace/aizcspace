# RAG 系统 - 向量数据库 + 知识图谱

> 基于 Weaviate + Neo4j 的混合 RAG 系统，支持向量检索和知识图谱推理

## 📋 技术选型

### 向量数据库：Weaviate
- **版本**: 1.24+
- **特性**:
  - 原生向量搜索
  - 混合检索（向量 + 关键词）
  - GraphQL API
  - 多租户支持
  - 实时索引

### 知识图谱：Neo4j
- **版本**: 5.15+
- **特性**:
  - 原生图数据库
  - Cypher 查询语言
  - 图算法库
  - 全文搜索
  - 可视化工具

### 架构设计

```
┌─────────────────────────────────────────────────────────────┐
│                    RAG 系统架构                              │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              用户查询                                 │  │
│  └────────────────────┬─────────────────────────────────┘  │
│                       │                                      │
│                       ↓                                      │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         RAG Service (Go)                              │  │
│  │  ┌────────────────────────────────────────────────┐  │  │
│  │  │  Query Analyzer                                 │  │  │
│  │  │  - 意图识别                                     │  │  │
│  │  │  - 实体提取                                     │  │  │
│  │  │  - 查询改写                                     │  │  │
│  │  └────────────────────────────────────────────────┘  │  │
│  └────────────────┬─────────────────┬───────────────────┘  │
│                   │                 │                        │
│         ┌─────────┴─────────┐      │                        │
│         ↓                   ↓      ↓                        │
│  ┌─────────────┐    ┌─────────────┐   ┌─────────────┐     │
│  │  Weaviate   │    │   Neo4j     │   │  Reranker   │     │
│  │  向量检索   │    │  图谱推理   │   │  结果重排   │     │
│  └──────┬──────┘    └──────┬──────┘   └──────┬──────┘     │
│         │                  │                   │             │
│         └──────────────────┴───────────────────┘             │
│                            ↓                                 │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         Response Generator                            │  │
│  │  - 融合多源结果                                       │  │
│  │  - LLM 生成答案                                       │  │
│  │  - 引用来源                                           │  │
│  └──────────────────────────────────────────────────────┘  │
│                            ↓                                 │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              最终答案 + 来源                          │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

## 部署配置

### 1. Weaviate 部署

#### Kubernetes Deployment

```yaml
# k8s/weaviate-deployment.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: weaviate-pvc
  namespace: gaas
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 100Gi
  storageClassName: standard
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: weaviate
  namespace: gaas
spec:
  replicas: 1
  selector:
    matchLabels:
      app: weaviate
  template:
    metadata:
      labels:
        app: weaviate
    spec:
      containers:
      - name: weaviate
        image: semitechnologies/weaviate:1.24.1
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 50051
          name: grpc
        env:
        - name: QUERY_DEFAULTS_LIMIT
          value: "25"
        - name: AUTHENTICATION_ANONYMOUS_ACCESS_ENABLED
          value: "false"
        - name: AUTHENTICATION_APIKEY_ENABLED
          value: "true"
        - name: AUTHENTICATION_APIKEY_ALLOWED_KEYS
          valueFrom:
            secretKeyRef:
              name: weaviate-secrets
              key: api-key
        - name: PERSISTENCE_DATA_PATH
          value: "/var/lib/weaviate"
        - name: DEFAULT_VECTORIZER_MODULE
          value: "none"
        - name: ENABLE_MODULES
          value: "text2vec-openai,text2vec-cohere,text2vec-huggingface,generative-openai"
        - name: CLUSTER_HOSTNAME
          value: "weaviate"
        resources:
          requests:
            memory: "4Gi"
            cpu: "2"
          limits:
            memory: "8Gi"
            cpu: "4"
        volumeMounts:
        - name: weaviate-data
          mountPath: /var/lib/weaviate
        livenessProbe:
          httpGet:
            path: /v1/.well-known/live
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /v1/.well-known/ready
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 5
      volumes:
      - name: weaviate-data
        persistentVolumeClaim:
          claimName: weaviate-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: weaviate
  namespace: gaas
spec:
  selector:
    app: weaviate
  ports:
  - name: http
    port: 8080
    targetPort: 8080
  - name: grpc
    port: 50051
    targetPort: 50051
  type: ClusterIP
---
apiVersion: v1
kind: Secret
metadata:
  name: weaviate-secrets
  namespace: gaas
type: Opaque
stringData:
  api-key: "your-weaviate-api-key-here"
```

### 2. Neo4j 部署

#### Kubernetes Deployment

```yaml
# k8s/neo4j-deployment.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: neo4j-data-pvc
  namespace: gaas
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 50Gi
  storageClassName: standard
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: neo4j-logs-pvc
  namespace: gaas
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 10Gi
  storageClassName: standard
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: neo4j
  namespace: gaas
spec:
  replicas: 1
  selector:
    matchLabels:
      app: neo4j
  template:
    metadata:
      labels:
        app: neo4j
    spec:
      containers:
      - name: neo4j
        image: neo4j:5.15-enterprise
        ports:
        - containerPort: 7474
          name: http
        - containerPort: 7687
          name: bolt
        env:
        - name: NEO4J_AUTH
          valueFrom:
            secretKeyRef:
              name: neo4j-secrets
              key: auth
        - name: NEO4J_ACCEPT_LICENSE_AGREEMENT
          value: "yes"
        - name: NEO4J_server_memory_heap_initial__size
          value: "2G"
        - name: NEO4J_server_memory_heap_max__size
          value: "4G"
        - name: NEO4J_server_memory_pagecache_size
          value: "2G"
        - name: NEO4J_dbms_security_procedures_unrestricted
          value: "apoc.*,gds.*"
        - name: NEO4J_dbms_security_procedures_allowlist
          value: "apoc.*,gds.*"
        - name: NEO4JLABS_PLUGINS
          value: '["apoc", "graph-data-science"]'
        resources:
          requests:
            memory: "4Gi"
            cpu: "2"
          limits:
            memory: "8Gi"
            cpu: "4"
        volumeMounts:
        - name: neo4j-data
          mountPath: /data
        - name: neo4j-logs
          mountPath: /logs
        livenessProbe:
          httpGet:
            path: /
            port: 7474
          initialDelaySeconds: 60
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /
            port: 7474
          initialDelaySeconds: 30
          periodSeconds: 5
      volumes:
      - name: neo4j-data
        persistentVolumeClaim:
          claimName: neo4j-data-pvc
      - name: neo4j-logs
        persistentVolumeClaim:
          claimName: neo4j-logs-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: neo4j
  namespace: gaas
spec:
  selector:
    app: neo4j
  ports:
  - name: http
    port: 7474
    targetPort: 7474
  - name: bolt
    port: 7687
    targetPort: 7687
  type: ClusterIP
---
apiVersion: v1
kind: Secret
metadata:
  name: neo4j-secrets
  namespace: gaas
type: Opaque
stringData:
  auth: "neo4j/your-secure-password-here"
```

### 3. 一键部署脚本

```bash
#!/bin/bash
# deploy-rag-stack.sh

set -e

echo "🚀 Deploying RAG Stack (Weaviate + Neo4j)..."

# 创建命名空间
kubectl create namespace gaas --dry-run=client -o yaml | kubectl apply -f -

# 部署 Weaviate
echo "📦 Deploying Weaviate..."
kubectl apply -f k8s/weaviate-deployment.yaml

# 等待 Weaviate 就绪
echo "⏳ Waiting for Weaviate to be ready..."
kubectl wait --for=condition=ready pod -l app=weaviate -n gaas --timeout=300s

# 部署 Neo4j
echo "📦 Deploying Neo4j..."
kubectl apply -f k8s/neo4j-deployment.yaml

# 等待 Neo4j 就绪
echo "⏳ Waiting for Neo4j to be ready..."
kubectl wait --for=condition=ready pod -l app=neo4j -n gaas --timeout=300s

# 验证部署
echo "✅ Verifying deployments..."
kubectl get pods -n gaas | grep -E "weaviate|neo4j"

echo "🎉 RAG Stack deployed successfully!"
echo ""
echo "📝 Connection Info:"
echo "  Weaviate: http://weaviate.gaas.svc.cluster.local:8080"
echo "  Neo4j HTTP: http://neo4j.gaas.svc.cluster.local:7474"
echo "  Neo4j Bolt: bolt://neo4j.gaas.svc.cluster.local:7687"
```

## Go 后端集成

### 1. 依赖配置

```go
// backend/go.mod
module github.com/gaas-platform/backend

require (
    // Weaviate 客户端
    github.com/weaviate/weaviate-go-client/v4 v4.13.1

    // Neo4j 客户端
    github.com/neo4j/neo4j-go-driver/v5 v5.15.0

    // 向量 Embedding
    github.com/openai/openai-go v0.1.0

    // 其他依赖...
)
```

### 2. RAG 服务实现

```go
// backend/internal/rag/service.go
package rag

import (
    "context"
    "fmt"

    weaviate "github.com/weaviate/weaviate-go-client/v4/weaviate"
    "github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type RAGService struct {
    weaviateClient *weaviate.Client
    neo4jDriver    neo4j.DriverWithContext
    embeddingModel EmbeddingModel
    llmClient      LLMClient
}

func NewRAGService(
    weaviateURL string,
    weaviateAPIKey string,
    neo4jURI string,
    neo4jAuth neo4j.AuthToken,
) (*RAGService, error) {
    // 初始化 Weaviate 客户端
    cfg := weaviate.Config{
        Host:   weaviateURL,
        Scheme: "http",
        AuthConfig: weaviate.ApiKey{
            Value: weaviateAPIKey,
        },
    }
    weaviateClient, err := weaviate.NewClient(cfg)
    if err != nil {
        return nil, fmt.Errorf("failed to create Weaviate client: %w", err)
    }

    // 初始化 Neo4j 驱动
    neo4jDriver, err := neo4j.NewDriverWithContext(
        neo4jURI,
        neo4jAuth,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create Neo4j driver: %w", err)
    }

    return &RAGService{
        weaviateClient: weaviateClient,
        neo4jDriver:    neo4jDriver,
        embeddingModel: NewOpenAIEmbedding(),
        llmClient:      NewLLMClient(),
    }, nil
}

// Query 执行混合 RAG 查询
func (s *RAGService) Query(ctx context.Context, query string) (*RAGResponse, error) {
    // 1. 分析查询意图
    intent, entities := s.analyzeQuery(query)

    // 2. 并行执行向量检索和图谱查询
    vectorResults, graphResults := s.parallelSearch(ctx, query, entities)

    // 3. 融合结果
    fusedResults := s.fuseResults(vectorResults, graphResults)

    // 4. 重排序
    rerankedResults := s.rerank(query, fusedResults)

    // 5. 生成答案
    answer := s.generateAnswer(ctx, query, rerankedResults)

    return &RAGResponse{
        Answer:  answer,
        Sources: rerankedResults,
        Intent:  intent,
    }, nil
}

// 向量检索
func (s *RAGService) vectorSearch(ctx context.Context, query string, limit int) ([]Document, error) {
    // 生成查询向量
    queryVector, err := s.embeddingModel.Embed(ctx, query)
    if err != nil {
        return nil, err
    }

    // Weaviate 向量检索
    result, err := s.weaviateClient.GraphQL().Get().
        WithClassName("Document").
        WithFields(
            graphql.Field{Name: "content"},
            graphql.Field{Name: "title"},
            graphql.Field{Name: "metadata"},
            graphql.Field{Name: "_additional", Fields: []graphql.Field{
                {Name: "distance"},
                {Name: "id"},
            }},
        ).
        WithNearVector(s.weaviateClient.GraphQL().NearVectorArgBuilder().
            WithVector(queryVector).
            WithDistance(0.7),
        ).
        WithLimit(limit).
        Do(ctx)

    if err != nil {
        return nil, err
    }

    return s.parseWeaviateResults(result), nil
}

// 知识图谱查询
func (s *RAGService) graphSearch(ctx context.Context, entities []string) ([]GraphResult, error) {
    session := s.neo4jDriver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeRead,
    })
    defer session.Close(ctx)

    // Cypher 查询：查找实体及其关系
    query := `
        MATCH (e:Entity)
        WHERE e.name IN $entities
        OPTIONAL MATCH (e)-[r]->(related:Entity)
        RETURN e, r, related
        LIMIT 50
    `

    result, err := session.Run(ctx, query, map[string]interface{}{
        "entities": entities,
    })
    if err != nil {
        return nil, err
    }

    return s.parseNeo4jResults(result), nil
}
```

### 3. 数据摄取管道

```go
// backend/internal/rag/ingestion.go
package rag

// IngestDocument 摄取文档到 RAG 系统
func (s *RAGService) IngestDocument(ctx context.Context, doc *Document) error {
    // 1. 文档分块
    chunks := s.chunkDocument(doc)

    // 2. 生成向量并存储到 Weaviate
    if err := s.storeVectors(ctx, chunks); err != nil {
        return err
    }

    // 3. 提取实体和关系
    entities, relations := s.extractEntitiesAndRelations(doc)

    // 4. 存储到 Neo4j 知识图谱
    if err := s.storeGraph(ctx, entities, relations); err != nil {
        return err
    }

    return nil
}

// 存储向量到 Weaviate
func (s *RAGService) storeVectors(ctx context.Context, chunks []Chunk) error {
    for _, chunk := range chunks {
        // 生成向量
        vector, err := s.embeddingModel.Embed(ctx, chunk.Content)
        if err != nil {
            return err
        }

        // 存储到 Weaviate
        _, err = s.weaviateClient.Data().Creator().
            WithClassName("Document").
            WithProperties(map[string]interface{}{
                "content":  chunk.Content,
                "title":    chunk.Title,
                "metadata": chunk.Metadata,
            }).
            WithVector(vector).
            Do(ctx)

        if err != nil {
            return err
        }
    }
    return nil
}

// 存储知识图谱到 Neo4j
func (s *RAGService) storeGraph(ctx context.Context, entities []Entity, relations []Relation) error {
    session := s.neo4jDriver.NewSession(ctx, neo4j.SessionConfig{
        AccessMode: neo4j.AccessModeWrite,
    })
    defer session.Close(ctx)

    // 创建实体
    for _, entity := range entities {
        query := `
            MERGE (e:Entity {id: $id})
            SET e.name = $name,
                e.type = $type,
                e.properties = $properties
        `
        _, err := session.Run(ctx, query, map[string]interface{}{
            "id":         entity.ID,
            "name":       entity.Name,
            "type":       entity.Type,
            "properties": entity.Properties,
        })
        if err != nil {
            return err
        }
    }

    // 创建关系
    for _, rel := range relations {
        query := `
            MATCH (from:Entity {id: $fromId})
            MATCH (to:Entity {id: $toId})
            MERGE (from)-[r:` + rel.Type + `]->(to)
            SET r.properties = $properties
        `
        _, err := session.Run(ctx, query, map[string]interface{}{
            "fromId":     rel.FromID,
            "toId":       rel.ToID,
            "properties": rel.Properties,
        })
        if err != nil {
            return err
        }
    }

    return nil
}
```

## Helm Chart 集成

```yaml
# helm/gaas-platform/values.yaml

# Weaviate 配置
weaviate:
  enabled: true
  image:
    repository: semitechnologies/weaviate
    tag: 1.24.1
  persistence:
    size: 100Gi
  resources:
    requests:
      memory: 4Gi
      cpu: 2
    limits:
      memory: 8Gi
      cpu: 4
  apiKey: "your-api-key"

# Neo4j 配置
neo4j:
  enabled: true
  image:
    repository: neo4j
    tag: 5.15-enterprise
  persistence:
    data:
      size: 50Gi
    logs:
      size: 10Gi
  resources:
    requests:
      memory: 4Gi
      cpu: 2
    limits:
      memory: 8Gi
      cpu: 4
  auth:
    password: "your-secure-password"
  plugins:
    - apoc
    - graph-data-science

# RAG 服务配置
rag:
  enabled: true
  weaviateURL: "http://weaviate:8080"
  neo4jURI: "bolt://neo4j:7687"
  embeddingModel: "text-embedding-3-large"
  rerankerModel: "bge-reranker-large"
```

## API 端点

```go
// backend/internal/api/rag.go

// POST /api/v1/rag/query
// 查询 RAG 系统
func (h *RAGHandler) Query(c *gin.Context) {
    var req RAGQueryRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    response, err := h.ragService.Query(c.Request.Context(), req.Query)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, response)
}

// POST /api/v1/rag/ingest
// 摄取文档
func (h *RAGHandler) Ingest(c *gin.Context) {
    var req IngestRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    if err := h.ragService.IngestDocument(c.Request.Context(), &req.Document); err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{"message": "Document ingested successfully"})
}
```

## 监控和维护

### Prometheus 指标

```go
// backend/internal/rag/metrics.go

var (
    ragQueryDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "rag_query_duration_seconds",
            Help: "RAG query duration in seconds",
        },
        []string{"type"}, // vector, graph, fusion
    )

    ragQueryTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "rag_query_total",
            Help: "Total number of RAG queries",
        },
        []string{"status"}, // success, error
    )
)
```

### 健康检查

```bash
# Weaviate 健康检查
curl http://weaviate.gaas.svc.cluster.local:8080/v1/.well-known/ready

# Neo4j 健康检查
curl http://neo4j.gaas.svc.cluster.local:7474/
```

---

**创建时间**: 2026-01-24
**维护者**: GAAS Platform Team
**技术栈**: Weaviate + Neo4j + Go
