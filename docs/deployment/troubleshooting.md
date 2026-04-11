# GAAS Platform 故障排查指南

本文档提供 GAAS Platform 常见问题的排查方法和解决方案。

## 目录

- [常见问题](#常见问题)
- [日志分析](#日志分析)
- [性能调优](#性能调优)
- [网络问题](#网络问题)
- [数据库问题](#数据库问题)
- [容器问题](#容器问题)
- [Kubernetes 问题](#kubernetes-问题)

---

## 常见问题

### 1. 服务启动失败

#### 后端服务无法启动

**症状:**
```
Error: failed to connect to database
或
Error: listen tcp :8080: bind: address already in use
```

**排查步骤:**

```bash
# 1. 检查端口占用
sudo lsof -i :8080
sudo netstat -tlnp | grep 8080

# 2. 检查环境变量
echo $DATABASE_URL
echo $REDIS_URL

# 3. 检查配置文件
cat backend/config/config.yaml

# 4. 查看详细日志
docker logs gaas-backend --tail=100
```

**解决方案:**

```bash
# 端口被占用 - 更换端口
export SERVER_PORT=8081

# 数据库连接失败 - 检查数据库服务
docker ps | grep postgres
docker logs gaas-postgres --tail=50

# 配置文件错误 - 验证配置
./backend -config.validate
```

#### 前端构建失败

**症状:**
```
Error: Cannot find module 'xxx'
或
Error: Build failed with TypeScript errors
```

**排查步骤:**

```bash
# 1. 检查 Node.js 版本
node --version  # 需要 v18+

# 2. 清理依赖
rm -rf node_modules package-lock.json

# 3. 重新安装
npm install

# 4. 检查 TypeScript 错误
npm run type-check
```

**解决方案:**

```bash
# 更新 Node.js
nvm install 18
nvm use 18

# 清理缓存
npm cache clean --force

# 使用淘宝镜像
npm config set registry https://registry.npmmirror.com
```

### 2. 数据库连接问题

#### 连接超时

**症状:**
```
dial tcp: i/o timeout
或
connection refused
```

**排查步骤:**

```bash
# 1. 检查数据库服务状态
docker ps | grep postgres

# 2. 测试连接
psql $DATABASE_URL -c "SELECT 1"

# 3. 检查网络连通性
nc -zv localhost 5432

# 4. 检查连接数
psql $DATABASE_URL -c "SELECT count(*) FROM pg_stat_activity;"
```

**解决方案:**

```yaml
# 增加连接池配置
database:
  max_open_conns: 20
  max_idle_conns: 5
  conn_max_lifetime: 30m
```

#### 连接池耗尽

**症状:**
```
sql: database is closed
或
too many connections
```

**排查步骤:**

```sql
-- 查看当前连接
SELECT pid, state, query_start, query
FROM pg_stat_activity
WHERE state = 'active';

-- 查看等待连接
SELECT count(*)
FROM pg_stat_activity
WHERE state = 'idle in transaction';
```

**解决方案:**

```go
// 优化连接池配置
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(5 * time.Minute)

// 添加连接重试
func connectWithRetry(dsn string, maxRetries int) (*sql.DB, error) {
    var db *sql.DB
    var err error

    for i := 0; i < maxRetries; i++ {
        db, err = sql.Open("postgres", dsn)
        if err == nil {
            err = db.Ping()
            if err == nil {
                return db, nil
            }
        }
        time.Sleep(time.Second * time.Duration(i+1))
    }
    return nil, err
}
```

### 3. 内存问题

#### OOM (Out of Memory)

**症状:**
```
Killed process 1234 (gaas-backend) total-vm:2097152kB
或
runtime: out of memory
```

**排查步骤:**

```bash
# 1. 查看内存使用
docker stats gaas-backend

# 2. 查看系统内存
free -h
cat /proc/meminfo

# 3. Go 内存分析
curl http://localhost:8080/debug/pprof/heap > heap.prof
go tool pprof heap.prof

# 4. 查看 GC 日志
GODEBUG=gctrace=1 ./backend 2>&1 | grep gc
```

**解决方案:**

```go
// 限制内存使用
runtime.GOMAXPROCS(4)

// 添加内存限制 (Go 1.19+)
func init() {
    debug.SetMemoryLimit(4 << 30) // 4GB
}

// 优化数据结构
// 使用 sync.Pool 复用对象
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}
```

#### 内存泄漏

**排查步骤:**

```bash
# 1. 获取堆内存分析
curl http://localhost:8080/debug/pprof/heap > heap.prof

# 2. 对比不同时间点的内存
curl http://localhost:8080/debug/pprof/heap > heap1.prof
# 等待一段时间
curl http://localhost:8080/debug/pprof/heap > heap2.prof

# 3. 分析差异
go tool pprof --base heap1.prof heap2.prof

# 4. 查看 goroutine 泄漏
curl http://localhost:8080/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
```

---

## 日志分析

### 1. 日志级别配置

```yaml
# 开发环境
logging:
  level: debug
  format: text
  output: stdout

# 生产环境
logging:
  level: info
  format: json
  output: file
  file_path: /var/log/gaas/app.log
  max_size: 100
  max_backups: 5
  max_age: 30
```

### 2. 结构化日志查询

**使用 Loki:**
```logql
# 查询错误日志
{job="gaas-backend"} |= "ERROR"

# 查询特定用户的日志
{job="gaas-backend"} |= "user_id=12345"

# 查询慢请求
{job="gaas-backend"}
  | json
  | duration > 1

# 统计错误率
sum(rate({job="gaas-backend"} |= "ERROR" [5m]))
```

**使用 grep/awk:**
```bash
# 查找错误日志
grep "ERROR" /var/log/gaas/app.log

# 查找特定时间段的日志
awk '/2024-01-15 10:00:00/,/2024-01-15 11:00:00/' app.log

# 统计错误数量
grep -c "ERROR" app.log

# 查找慢查询
grep "slow query" app.log | awk '{print $4}' | sort | uniq -c | sort -rn
```

### 3. 日志聚合分析

```bash
# 使用 jq 处理 JSON 日志
cat app.log | jq 'select(.level == "ERROR")'

# 统计 HTTP 状态码
cat app.log | jq -r '.status_code' | sort | uniq -c

# 查找最慢的请求
cat app.log | jq -s 'sort_by(.duration) | reverse | .[0:10]'
```

---

## 性能调优

### 1. 数据库性能优化

#### 慢查询分析

```sql
-- 启用慢查询日志
ALTER SYSTEM SET log_min_duration_statement = 1000;
SELECT pg_reload_conf();

-- 查看慢查询
SELECT
    query,
    calls,
    total_time,
    mean_time,
    rows
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;

-- 查看表统计信息
SELECT
    schemaname,
    tablename,
    n_tup_ins,
    n_tup_upd,
    n_tup_del,
    n_live_tup,
    n_dead_tup
FROM pg_stat_user_tables
ORDER BY n_dead_tup DESC;
```

#### 索引优化

```sql
-- 查找缺少索引的表
SELECT
    schemaname,
    tablename,
    seq_scan,
    seq_tup_read,
    idx_scan,
    n_tup_ins,
    n_tup_upd,
    n_tup_del
FROM pg_stat_user_tables
WHERE seq_scan > 0
ORDER BY seq_tup_read DESC;

-- 查看索引使用情况
SELECT
    schemaname,
    tablename,
    indexrelname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

### 2. Go 应用性能优化

#### CPU Profiling

```bash
# 生成 CPU profile
curl http://localhost:8080/debug/pprof/profile?seconds=30 > cpu.prof

# 分析
go tool pprof cpu.prof

# 在 pprof 中
(pprof) top
(pprof) list function_name
(pprof) web
```

#### 内存优化

```go
// 1. 使用对象池
type BufferPool struct {
    pool sync.Pool
}

func NewBufferPool() *BufferPool {
    return &BufferPool{
        pool: sync.Pool{
            New: func() interface{} {
                return make([]byte, 4096)
            },
        },
    }
}

func (p *BufferPool) Get() []byte {
    return p.pool.Get().([]byte)
}

func (p *BufferPool) Put(b []byte) {
    if cap(b) == 4096 {
        p.pool.Put(b)
    }
}

// 2. 预分配切片
func processItems(items []Item) []Result {
    results := make([]Result, 0, len(items)) // 预分配
    for _, item := range items {
        results = append(results, process(item))
    }
    return results
}

// 3. 避免字符串拼接
func buildQuery(params map[string]string) string {
    var buf strings.Builder
    buf.Grow(1024) // 预分配
    for k, v := range params {
        buf.WriteString(k)
        buf.WriteString("=")
        buf.WriteString(v)
        buf.WriteString("&")
    }
    return buf.String()
}
```

### 3. 前端性能优化

#### 构建优化

```javascript
// vite.config.js
export default {
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          vendor: ['react', 'react-dom'],
          charts: ['echarts', 'recharts'],
          blockchain: ['wagmi', 'viem', '@aptos-labs/ts-sdk']
        }
      }
    },
    chunkSizeWarningLimit: 1000,
    minify: 'terser',
    terserOptions: {
      compress: {
        drop_console: true,
        drop_debugger: true
      }
    }
  }
}
```

#### 运行时优化

```javascript
// 1. 使用 React.memo
const ExpensiveComponent = React.memo(({ data }) => {
  return <div>{/* 复杂渲染 */}</div>
}, (prevProps, nextProps) => {
  return prevProps.data.id === nextProps.data.id
})

// 2. 使用 useMemo
const processedData = useMemo(() => {
  return expensiveComputation(data)
}, [data])

// 3. 使用 useCallback
const handleClick = useCallback(() => {
  doSomething(id)
}, [id])

// 4. 虚拟列表
import { FixedSizeList } from 'react-window'

function VirtualList({ items }) {
  return (
    <FixedSizeList
      height={500}
      itemCount={items.length}
      itemSize={50}
    >
      {({ index, style }) => (
        <div style={style}>{items[index]}</div>
      )}
    </FixedSizeList>
  )
}
```

---

## 网络问题

### 1. 连接问题排查

```bash
# 测试连通性
ping api.gaas-platform.io

# 检查 DNS
nslookup api.gaas-platform.io
dig api.gaas-platform.io

# 检查路由
traceroute api.gaas-platform.io

# 测试端口
nc -zv api.gaas-platform.io 443
telnet api.gaas-platform.io 443

# SSL 证书检查
openssl s_client -connect api.gaas-platform.io:443 -servername api.gaas-platform.io
```

### 2. 网络性能测试

```bash
# 使用 curl 测试
 curl -w "@curl-format.txt" -o /dev/null -s http://localhost:8080/api/v1/health

# curl-format.txt
    time_namelookup:  %{time_namelookup}
       time_connect:  %{time_connect}
    time_appconnect:  %{time_appconnect}
   time_pretransfer:  %{time_pretransfer}
      time_redirect:  %{time_redirect}
 time_starttransfer:  %{time_starttransfer}
                    ----------
         time_total:  %{time_total}

# 使用 httpstat
httpstat http://localhost:8080/api/v1/health
```

### 3. 防火墙问题

```bash
# 检查防火墙规则
sudo iptables -L -n | grep 8080
sudo ufw status

# 开放端口
sudo ufw allow 8080/tcp
sudo ufw allow 443/tcp

# 检查 SELinux
getenforce
sudo setenforce 0  # 临时关闭
```

---

## 数据库问题

### 1. PostgreSQL 常见问题

#### 锁等待

```sql
-- 查看锁等待
SELECT
    blocked_locks.pid AS blocked_pid,
    blocked_activity.usename AS blocked_user,
    blocking_locks.pid AS blocking_pid,
    blocking_activity.usename AS blocking_user,
    blocked_activity.query AS blocked_statement,
    blocking_activity.query AS blocking_statement
FROM pg_catalog.pg_locks blocked_locks
JOIN pg_catalog.pg_stat_activity blocked_activity ON blocked_activity.pid = blocked_locks.pid
JOIN pg_catalog.pg_locks blocking_locks ON blocking_locks.locktype = blocked_locks.locktype
    AND blocking_locks.relation = blocked_locks.relation
    AND blocking_locks.pid != blocked_locks.pid
JOIN pg_catalog.pg_stat_activity blocking_activity ON blocking_activity.pid = blocking_locks.pid
WHERE NOT blocked_locks.granted;

-- 终止阻塞进程
SELECT pg_terminate_backend(blocking_pid);
```

#### 死元组清理

```sql
-- 查看死元组比例
SELECT
    schemaname,
    tablename,
    n_live_tup,
    n_dead_tup,
    round(n_dead_tup::numeric/nullif(n_live_tup + n_dead_tup, 0)::numeric * 100, 2) as dead_pct
FROM pg_stat_user_tables
ORDER BY dead_pct DESC;

-- 手动执行 VACUUM
VACUUM ANALYZE table_name;

-- 查看自动清理状态
SELECT
    relname,
    last_vacuum,
    last_autovacuum,
    last_analyze,
    last_autoanalyze
FROM pg_stat_user_tables;
```

### 2. Redis 常见问题

#### 内存不足

```bash
# 查看内存使用
redis-cli INFO memory

# 查看大 key
redis-cli --bigkeys

# 设置内存策略
redis-cli CONFIG SET maxmemory-policy allkeys-lru
```

#### 连接问题

```bash
# 查看连接数
redis-cli INFO clients

# 查看慢查询
redis-cli SLOWLOG GET 10

# 重置慢查询日志
redis-cli SLOWLOG RESET
```

---

## 容器问题

### 1. Docker 常见问题

#### 容器无法启动

```bash
# 查看容器日志
docker logs container_name

# 查看容器详情
docker inspect container_name

# 检查资源限制
docker stats container_name

# 进入容器调试
docker exec -it container_name /bin/sh
```

#### 镜像问题

```bash
# 清理未使用的镜像
docker image prune -a

# 查看镜像历史
docker history image_name

# 导出/导入镜像
docker save image_name > image.tar
docker load < image.tar
```

### 2. Docker Compose 问题

```bash
# 重建服务
docker compose up -d --build

# 查看服务状态
docker compose ps

# 查看服务日志
docker compose logs -f service_name

# 扩展服务
docker compose up -d --scale backend=3
```

---

## Kubernetes 问题

### 1. Pod 问题排查

```bash
# 查看 Pod 状态
kubectl get pods -n gaas-platform

# 查看 Pod 详情
kubectl describe pod pod-name -n gaas-platform

# 查看 Pod 日志
kubectl logs pod-name -n gaas-platform
kubectl logs pod-name -n gaas-platform --previous

# 进入 Pod
kubectl exec -it pod-name -n gaas-platform -- /bin/sh

# 查看 Pod 事件
kubectl get events -n gaas-platform --sort-by='.lastTimestamp'
```

### 2. 资源问题

```bash
# 查看资源使用
kubectl top pods -n gaas-platform
kubectl top nodes

# 查看资源配额
kubectl describe resourcequota -n gaas-platform

# 查看限制范围
kubectl describe limitrange -n gaas-platform
```

### 3. 网络问题

```bash
# 测试 Pod 连通性
kubectl run -it --rm debug --image=busybox:1.28 --restart=Never -- sh

# 查看 Service
kubectl get svc -n gaas-platform
kubectl describe svc service-name -n gaas-platform

# 查看 Endpoints
kubectl get endpoints service-name -n gaas-platform

# 查看 Ingress
kubectl get ingress -n gaas-platform
kubectl describe ingress ingress-name -n gaas-platform
```

### 4. 存储问题

```bash
# 查看 PVC
kubectl get pvc -n gaas-platform

# 查看 PV
kubectl get pv

# 查看 StorageClass
kubectl get storageclass

# 查看 Pod 存储挂载
kubectl describe pod pod-name -n gaas-platform | grep -A 10 "Volumes"
```

---

## 诊断脚本

### 1. 健康检查脚本

```bash
#!/bin/bash
# health-check.sh

echo "=== GAAS Platform Health Check ==="

# 检查服务状态
echo "Checking services..."
docker ps --format "table {{.Names}}\t{{.Status}}"

# 检查端口
echo -e "\nChecking ports..."
for port in 8080 3000 5432 6379; do
    if nc -zv localhost $port 2>/dev/null; then
        echo "Port $port: OK"
    else
        echo "Port $port: FAILED"
    fi
done

# 检查 API 健康
echo -e "\nChecking API health..."
if curl -s http://localhost:8080/health | grep -q "healthy"; then
    echo "API: OK"
else
    echo "API: FAILED"
fi

# 检查数据库
echo -e "\nChecking database..."
if docker exec gaas-postgres pg_isready -U postgres > /dev/null 2>&1; then
    echo "Database: OK"
else
    echo "Database: FAILED"
fi

# 检查 Redis
echo -e "\nChecking Redis..."
if docker exec gaas-redis redis-cli ping | grep -q "PONG"; then
    echo "Redis: OK"
else
    echo "Redis: FAILED"
fi

echo -e "\n=== Health Check Complete ==="
```

### 2. 性能分析脚本

```bash
#!/bin/bash
# performance-check.sh

echo "=== GAAS Platform Performance Check ==="

# 系统资源
echo "System Resources:"
echo "CPU: $(top -bn1 | grep "Cpu(s)" | awk '{print $2}')%"
echo "Memory: $(free | grep Mem | awk '{printf "%.2f%%", $3/$2 * 100.0}')"
echo "Disk: $(df -h / | tail -1 | awk '{print $5}')"

# 容器资源
echo -e "\nContainer Resources:"
docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.BlockIO}}"

# API 性能测试
echo -e "\nAPI Performance:"
curl -w "\nTime: %{time_total}s\n" -o /dev/null -s http://localhost:8080/api/v1/health

# 数据库性能
echo -e "\nDatabase Performance:"
docker exec gaas-postgres psql -U postgres -c "
SELECT
    datname,
    numbackends,
    xact_commit,
    xact_rollback,
    blks_read,
    blks_hit,
    round(blks_hit::numeric/nullif(blks_hit+blks_read, 0)*100, 2) as cache_hit_ratio
FROM pg_stat_database
WHERE datname = 'gaas';
"

echo -e "\n=== Performance Check Complete ==="
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
