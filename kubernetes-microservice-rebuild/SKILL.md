---
name: kubernetes-microservice-rebuild
description: Systematic approach to diagnosing K8S deployment issues, identifying configuration problems (Secrets, connection strings), and providing complete rebuild/redeploy workflows for Go microservice platforms
triggers:
  - When analyzing production K8S cluster issues causing service restarts
  - When user needs to rebuild and redeploy microservices to K8S
  - When troubleshooting database connectivity problems in K8S
  - When providing comprehensive compile-package-deploy guides
---

# Kubernetes Microservice Rebuild Guide

## When to Use

- Analyzing production K8S cluster issues causing service restarts
- Needing to rebuild and redeploy microservices to K8S
- Troubleshooting database connectivity problems in K8S
- Providing comprehensive compile-package-deploy guides

## Step 1: Initial Assessment

- Determine if project files exist locally or need to work from documentation/memory
- Identify all backend microservices (typically in `backend/cmd/*`)
- Catalog available Dockerfiles and their patterns
- Check Helm chart structure (Chart.yaml, values.yaml, templates/)
- Verify build prerequisites: Go version, Docker, Helm, kubectl access

## Step 2: K8S Cluster Diagnosis

Key commands:
```
kubectl get pods -n <namespace>                    # Identify high restart counts
kubectl get secrets/configmaps -n <namespace>      # Check for missing Secrets
kubectl describe pod <problem-pod>                 # Examine probes, env vars
kubectl logs <pod>                                  # Pattern analysis
```

Common patterns:
- **Missing Secret** → probes use default "root" → auth failures
- **Malformed connection strings** (typos in hostnames)
- **Database name mismatches** between app config and actual DB
- **Password/auth method mismatches** (trust vs scram-sha-256)

## Step 3: Database Connection Analysis

- Inspect `pg_hba.conf` if accessible (trust local vs scram-sha-256 remote)
- Test manually: `kubectl exec` into pod → `psql` test connection
- **Key anomaly**: `pg_isready -U invalid_user` may return 0 if socket connects before auth check
- Identify valid roles: `SELECT usename FROM pg_user;`
- Verify services use correct POSTGRES_USER from Secret
- Check StatefulSets declare required Secrets (envFrom or env.valueFrom)

## Step 4: Docker Build Strategy

Typical multi-stage build pattern:

```dockerfile
# Builder stage
FROM golang:1.24-alpine AS builder
RUN apk add --no-cache git ca-certificates tzdata
ENV GOPROXY=https://goproxy.cn,direct
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o <service> cmd/<service>/main.go

# Runtime stage
FROM alpine:3.19
RUN addgroup -g 1000 gaas && adduser -D -u 1000 -G gaas gaas
COPY --from=builder /app/<service> .
USER gaas
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \\
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1
CMD ["./<service>"]
```

Build commands:
```
docker build -f backend/Dockerfile.<service> -t <registry>/<service>:<tag> .
docker push <registry>/<service>:<tag>
```

Batch build: iterate over `backend/cmd/*/` directories.

## Step 5: Helm Configuration Fixes

Update `values.yaml`:
- `global.imageRegistry` → your registry
- `image.tag` → new version
- Replace passwords: `changeme` → strong passwords
- Fix connection strings: use FQDN `<svc>.<namespace>.svc.cluster.local`

Ensure required Secrets exist **before** deployment:
- POSTGRES_USER/POSTGRES_PASSWORD for database StatefulSets
- Application-specific DB connection secrets

## Step 6: Deployment Sequence

1. Create/update critical Secrets FIRST
2. Build and push all service images
3. Update Helm values with new tags
4. `helm upgrade --install --wait --timeout 5m`
5. Monitor: `kubectl get pods -w`, `kubectl get events`
6. Verify no CrashLoopBackOff, check logs for DB connections
7. Test health endpoints (port-forward or ingress)

## Step 7: Verification Checklist

- [ ] All Pods in Running state (stable, no restarts)
- [ ] Database connections established (logs show "connected")
- [ ] Health endpoints return 200
- [ ] No authentication errors in logs
- [ ] HPAs functioning without excessive restarts
- [ ] Network connectivity between services

## Step 8: Rollback Plan

```
helm rollback <release> <revision>
```

- Keep previous image tags in registry
- Document changes for audit trail
- Have DB migration reversal strategy if schema changed

## Step 9: Post-Deployment

- Enable ResourceQuota and LimitRange
- Configure NetworkPolicy (least-privilege)
- Set up TLS for ingress and service-to-service
- Implement backup for PostgreSQL and MinIO
- Configure centralized logging (Elasticsearch/Fluentd)
- Set up Prometheus alerts

## Pitfalls to Avoid

- ✗ Assuming Secrets exist: always `kubectl get secret <name> -o yaml`
- ✗ Typos in hostnames: use full FQDN
- ✗ Forgetting to push images → ImagePullBackOff
- ✗ Not using `--wait` on helm upgrade
- ✗ Changing DB passwords without updating all dependent Secrets
- ✗ Overlooking that probes may run as root (match container user)
- ✗ StorageClass mismatch in StatefulSet volumeClaimTemplates
- ✗ Using default 'changeme' passwords in production

## References

- Kubernetes probes: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#container-probes
- PostgreSQL pg_hba.conf authentication methods
- Docker multi-stage builds: https://docs.docker.com/develop/develop-images/multistage-build/
- Helm best practices: https://helm.sh/docs/topics/best_practices/
