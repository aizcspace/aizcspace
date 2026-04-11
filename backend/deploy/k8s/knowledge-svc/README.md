# Knowledge Service - Kubernetes Deployment

Knowledge-svc is a standalone microservice for managing knowledge bases with vector search capabilities using Weaviate.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Knowledge-svc                          │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐ │
│  │   HTTP API  │  │  Business   │  │  Vector Store       │ │
│  │   (Gin)     │──│   Logic     │──│  (Weaviate)         │ │
│  └─────────────┘  └─────────────┘  └─────────────────────┘ │
│         │                  │                                  │
│  ┌─────────────┐  ┌─────────────────────┐                   │
│  │  Metadata   │  │  Embedding Service  │                   │
│  │  (PostgreSQL)│  │  (OpenAI)          │                   │
│  └─────────────┘  └─────────────────────┘                   │
└─────────────────────────────────────────────────────────────┘
```

## Prerequisites

- Kubernetes cluster with kubectl configured
- Access to `registry.aizcspace.com`
- PostgreSQL database (shared with gaas namespace)
- Redis (shared with gaas namespace)
- Weaviate instance at `10.54.0.17:8080`
- OpenAI API Key for embeddings

## Deployment Files

| File | Description |
|------|-------------|
| `namespace.yaml` | Namespace definition |
| `configmap.yaml` | Non-sensitive configuration |
| `secret.yaml` | Sensitive credentials template |
| `deployment.yaml` | Main deployment with 2 replicas |
| `service.yaml` | ClusterIP services |
| `hpa.yaml` | Horizontal Pod Autoscaler |
| `networkpolicy.yaml` | Network security rules |
| `servicemonitor.yaml` | Prometheus monitoring |
| `kustomization.yaml` | Kustomize configuration |

## Quick Deploy

### Option 1: Using the build script

```bash
cd /path/to/backend

# Build and deploy
./cmd/knowledge-svc/build-and-deploy.sh

# Or with custom version
VERSION=v1.2.3 ./cmd/knowledge-svc/build-and-deploy.sh
```

### Option 2: Manual deployment

```bash
cd deploy/k8s/knowledge-svc

# 1. Create namespace
kubectl apply -f namespace.yaml

# 2. Set secrets (replace with actual values)
kubectl create secret generic knowledge-svc-secrets \
  -n knowledge-svc \
  --from-literal=DATABASE_PASSWORD=your-password \
  --from-literal=OPENAI_API_KEY=your-openai-key \
  --from-literal=JWT_SECRET=your-jwt-secret

# 3. Apply all configurations
kubectl apply -k .

# 4. Wait for rollout
kubectl rollout status deployment/knowledge-svc -n knowledge-svc
```

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8085 | HTTP server port |
| `DATABASE_HOST` | postgres.gaas.svc.cluster.local | PostgreSQL host |
| `DATABASE_PORT` | 5432 | PostgreSQL port |
| `REDIS_HOST` | redis.gaas.svc.cluster.local | Redis host |
| `WEAVIATE_HOST` | 10.54.0.17:8080 | Weaviate endpoint |
| `EMBEDDING_MODEL` | text-embedding-3-small | OpenAI embedding model |
| `CHUNK_SIZE` | 1000 | Document chunk size |
| `TOP_K` | 10 | Default search results |

### Secrets

Create secrets before deployment:

```bash
kubectl create secret generic knowledge-svc-secrets \
  -n knowledge-svc \
  --from-literal=DATABASE_PASSWORD=xxx \
  --from-literal=DATABASE_USER=gaas \
  --from-literal=REDIS_PASSWORD=xxx \
  --from-literal=OPENAI_API_KEY=sk-xxx \
  --from-literal=WEAVIATE_API_KEY=xxx \
  --from-literal=JWT_SECRET=xxx
```

## Testing

### Port-forward for local testing

```bash
kubectl port-forward svc/knowledge-svc 8085:8085 -n knowledge-svc
```

### Run tests

```bash
# With authentication
export AUTH_TOKEN=your-jwt-token
./cmd/knowledge-svc/test-service.sh

# Without authentication (basic checks only)
./cmd/knowledge-svc/test-service.sh
```

### Manual API tests

```bash
# Health check
curl http://localhost:8085/health

# Create knowledge base
curl -X POST http://localhost:8085/v1/knowledge/bases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name": "Test KB", "description": "Test"}'

# List knowledge bases
curl http://localhost:8085/v1/knowledge/bases \
  -H "Authorization: Bearer $TOKEN"

# Search
curl -X POST http://localhost:8085/v1/knowledge/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"knowledge_base_id": "xxx", "query": "test"}'
```

## Monitoring

### Check pod status

```bash
kubectl get pods -n knowledge-svc
kubectl logs -f deployment/knowledge-svc -n knowledge-svc
```

### Check HPA

```bash
kubectl get hpa -n knowledge-svc
```

### Metrics

Prometheus metrics available at: `http://knowledge-svc:8085/metrics`

Key metrics:
- `http_requests_total` - Total HTTP requests
- `http_request_duration_seconds` - Request latency
- `embedding_requests_total` - Embedding generation count
- `vector_search_duration_seconds` - Vector search latency

## Troubleshooting

### Pod not starting

```bash
# Check events
kubectl get events -n knowledge-svc --sort-by='.lastTimestamp'

# Check pod logs
kubectl logs deployment/knowledge-svc -n knowledge-svc

# Check resource limits
kubectl describe pod <pod-name> -n knowledge-svc
```

### Database connection issues

```bash
# Test connectivity from pod
kubectl exec -it deployment/knowledge-svc -n knowledge-svc -- sh
nc -zv postgres.gaas.svc.cluster.local 5432
```

### Weaviate connection issues

```bash
# Test Weaviate from pod
kubectl exec -it deployment/knowledge-svc -n knowledge-svc -- sh
nc -zv 10.54.0.17 8080
```

## Updates

### Rolling update

```bash
# Update image
kubectl set image deployment/knowledge-svc \
  knowledge-svc=registry.aizcspace.com/gaas/knowledge-svc:v1.2.3 \
  -n knowledge-svc

# Watch rollout
kubectl rollout status deployment/knowledge-svc -n knowledge-svc
```

### Rollback

```bash
kubectl rollout undo deployment/knowledge-svc -n knowledge-svc
```

## API Gateway Integration

Add to your API Gateway configuration to route `/v2/knowledge/*` to knowledge-svc:

```yaml
# Example gateway route configuration
routes:
  - path: /v2/knowledge/*
    service: knowledge-svc.knowledge-svc.svc.cluster.local:8085
    stripPrefix: false
    authRequired: true
```

## Version History

| Version | Date | Changes |
|---------|------|---------|
| v1.2.2 | 2026-04-08 | Initial standalone deployment |

## References

- [Weaviate Documentation](https://weaviate.io/developers/weaviate)
- [OpenAI Embeddings](https://platform.openai.com/docs/guides/embeddings)
- [Kubernetes Deployment Guide](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)
