# GAAS Platform 监控指南

本文档介绍如何配置和使用 GAAS Platform 的监控系统，包括 Prometheus、Grafana 和告警规则。

## 目录

- [架构概述](#架构概述)
- [Prometheus 配置](#prometheus-配置)
- [Grafana 仪表盘](#grafana-仪表盘)
- [告警规则](#告警规则)
- [日志聚合](#日志聚合)
- [链路追踪](#链路追踪)
- [性能监控](#性能监控)

---

## 架构概述

### 监控组件

```
┌─────────────────────────────────────────────────────────────┐
│                      GAAS Platform                          │
│                                                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │   Backend    │  │   Frontend   │  │   Bifrost    │      │
│  │  /metrics    │  │  /metrics    │  │  /metrics    │      │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘      │
└─────────┼─────────────────┼─────────────────┼──────────────┘
          │                 │                 │
          └─────────────────┼─────────────────┘
                            │
                    ┌───────▼────────┐
                    │  Prometheus    │
                    │  (数据收集)     │
                    └───────┬────────┘
                            │
            ┌───────────────┼───────────────┐
            │               │               │
    ┌───────▼──────┐ ┌──────▼───────┐ ┌──────▼───────┐
    │   Grafana    │ │   Alertmanager│ │    Loki      │
    │  (可视化)     │ │   (告警通知)  │ │  (日志聚合)   │
    └──────────────┘ └──────────────┘ └──────────────┘
```

### 监控维度

| 维度 | 工具 | 说明 |
|------|------|------|
| 指标监控 | Prometheus | CPU、内存、请求量、延迟等 |
| 可视化 | Grafana | 仪表盘、图表展示 |
| 日志管理 | Loki | 日志收集、查询 |
| 链路追踪 | Jaeger | 分布式追踪 |
| 告警通知 | Alertmanager | 告警路由、通知 |

---

## Prometheus 配置

### 1. 安装 Prometheus

**使用 Helm 安装:**
```bash
# 添加 Prometheus Helm 仓库
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update

# 安装 Prometheus
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  --create-namespace \
  --set prometheus.prometheusSpec.retention=30d \
  --set prometheus.prometheusSpec.storageSpec.volumeClaimTemplate.spec.resources.requests.storage=50Gi
```

**使用 Docker Compose:**
```yaml
version: '3.8'

services:
  prometheus:
    image: prom/prometheus:latest
    container_name: gaas-prometheus
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--storage.tsdb.retention.time=30d'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--web.enable-lifecycle'
    networks:
      - gaas-network
    restart: unless-stopped

volumes:
  prometheus_data:
```

### 2. Prometheus 配置

**prometheus.yml:**
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s
  external_labels:
    cluster: gaas-platform
    replica: '{{.ExternalURL}}'

# 告警规则文件
rule_files:
  - /etc/prometheus/rules/*.yml

# 抓取配置
scrape_configs:
  # Prometheus 自身监控
  - job_name: 'prometheus'
    static_configs:
      - targets: ['localhost:9090']

  # GAAS Backend
  - job_name: 'gaas-backend'
    static_configs:
      - targets: ['backend:8080']
    metrics_path: /metrics
    scrape_interval: 10s
    scrape_timeout: 5s

  # GAAS Frontend
  - job_name: 'gaas-frontend'
    static_configs:
      - targets: ['frontend:80']
    metrics_path: /metrics
    scrape_interval: 15s

  # Bifrost Gateway
  - job_name: 'bifrost-gateway'
    static_configs:
      - targets: ['bifrost:7090']
    metrics_path: /metrics
    scrape_interval: 10s

  # PostgreSQL Exporter
  - job_name: 'postgres-exporter'
    static_configs:
      - targets: ['postgres-exporter:9187']
    scrape_interval: 15s

  # Redis Exporter
  - job_name: 'redis-exporter'
    static_configs:
      - targets: ['redis-exporter:9121']
    scrape_interval: 15s

  # Node Exporter
  - job_name: 'node-exporter'
    static_configs:
      - targets: ['node-exporter:9100']
    scrape_interval: 15s

  # Kubernetes 服务发现
  - job_name: 'kubernetes-pods'
    kubernetes_sd_configs:
      - role: pod
        namespaces:
          names:
            - gaas-platform
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
        action: replace
        target_label: __metrics_path__
        regex: (.+)
      - source_labels: [__address__, __meta_kubernetes_pod_annotation_prometheus_io_port]
        action: replace
        regex: ([^:]+)(?::\d+)?;(\d+)
        replacement: $1:$2
        target_label: __address__
      - action: labelmap
        regex: __meta_kubernetes_pod_label_(.+)
      - source_labels: [__meta_kubernetes_namespace]
        action: replace
        target_label: kubernetes_namespace
      - source_labels: [__meta_kubernetes_pod_name]
        action: replace
        target_label: kubernetes_pod_name

# 告警管理
alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

### 3. 自定义指标

**Go 应用指标示例:**
```go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP 请求指标
    HTTPRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "gaas_http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )

    HTTPRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "gaas_http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint"},
    )

    // 业务指标
    ActiveUsers = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "gaas_active_users",
            Help: "Number of active users",
        },
    )

    AITokensConsumed = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "gaas_ai_tokens_consumed_total",
            Help: "Total AI tokens consumed",
        },
        []string{"model", "provider"},
    )

    // 数据库指标
    DBConnections = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "gaas_db_connections",
            Help: "Number of database connections",
        },
        []string{"state"},
    )
)

// 中间件
func PrometheusMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.FullPath()
        method := c.Request.Method

        c.Next()

        status := strconv.Itoa(c.Writer.Status())
        duration := time.Since(start).Seconds()

        HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
        HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
    }
}
```

**Node.js 应用指标示例:**
```javascript
const promClient = require('prom-client');

// 创建指标
const httpRequestsTotal = new promClient.Counter({
    name: 'gaas_http_requests_total',
    help: 'Total number of HTTP requests',
    labelNames: ['method', 'endpoint', 'status']
});

const httpRequestDuration = new promClient.Histogram({
    name: 'gaas_http_request_duration_seconds',
    help: 'HTTP request duration in seconds',
    labelNames: ['method', 'endpoint'],
    buckets: [0.1, 0.3, 0.5, 0.7, 1, 3, 5, 7, 10]
});

// Express 中间件
function prometheusMiddleware(req, res, next) {
    const start = Date.now();

    res.on('finish', () => {
        const duration = (Date.now() - start) / 1000;
        const route = req.route ? req.route.path : req.path;

        httpRequestsTotal.inc({
            method: req.method,
            endpoint: route,
            status: res.statusCode
        });

        httpRequestDuration.observe(
            { method: req.method, endpoint: route },
            duration
        );
    });

    next();
}

// 暴露指标端点
app.get('/metrics', async (req, res) => {
    res.set('Content-Type', promClient.register.contentType);
    res.end(await promClient.register.metrics());
});
```

---

## Grafana 仪表盘

### 1. 安装 Grafana

**使用 Helm:**
```bash
helm install grafana grafana/grafana \
  --namespace monitoring \
  --set persistence.enabled=true \
  --set persistence.size=10Gi \
  --set adminPassword=admin123
```

**使用 Docker Compose:**
```yaml
services:
  grafana:
    image: grafana/grafana:latest
    container_name: gaas-grafana
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_USER=admin
      - GF_SECURITY_ADMIN_PASSWORD=admin123
      - GF_INSTALL_PLUGINS=grafana-clock-panel,grafana-simple-json-datasource
    volumes:
      - grafana_data:/var/lib/grafana
      - ./grafana/dashboards:/etc/grafana/provisioning/dashboards
      - ./grafana/datasources:/etc/grafana/provisioning/datasources
    networks:
      - gaas-network
    restart: unless-stopped
```

### 2. 数据源配置

**datasources/prometheus.yml:**
```yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: true
    editable: false

  - name: Loki
    type: loki
    access: proxy
    url: http://loki:3100
    editable: false

  - name: Jaeger
    type: jaeger
    access: proxy
    url: http://jaeger:16686
    editable: false
```

### 3. 仪表盘配置

**GAAS Platform Overview Dashboard:**
```json
{
  "dashboard": {
    "id": null,
    "title": "GAAS Platform Overview",
    "tags": ["gaas", "overview"],
    "timezone": "browser",
    "schemaVersion": 36,
    "refresh": "10s",
    "panels": [
      {
        "id": 1,
        "title": "HTTP Requests Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(gaas_http_requests_total[5m])",
            "legendFormat": "{{method}} {{endpoint}}"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 0, "y": 0}
      },
      {
        "id": 2,
        "title": "Request Duration (p99)",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.99, rate(gaas_http_request_duration_seconds_bucket[5m]))",
            "legendFormat": "{{method}} {{endpoint}}"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 12, "y": 0}
      },
      {
        "id": 3,
        "title": "Active Users",
        "type": "stat",
        "targets": [
          {
            "expr": "gaas_active_users",
            "legendFormat": "Active Users"
          }
        ],
        "gridPos": {"h": 4, "w": 6, "x": 0, "y": 8}
      },
      {
        "id": 4,
        "title": "AI Tokens Consumed",
        "type": "stat",
        "targets": [
          {
            "expr": "sum(rate(gaas_ai_tokens_consumed_total[1h]))",
            "legendFormat": "Tokens/hour"
          }
        ],
        "gridPos": {"h": 4, "w": 6, "x": 6, "y": 8}
      },
      {
        "id": 5,
        "title": "Error Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(gaas_http_requests_total{status=~\"5..\"}[5m]) / rate(gaas_http_requests_total[5m])",
            "legendFormat": "Error Rate"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 0, "y": 12}
      },
      {
        "id": 6,
        "title": "Database Connections",
        "type": "graph",
        "targets": [
          {
            "expr": "gaas_db_connections",
            "legendFormat": "{{state}}"
          }
        ],
        "gridPos": {"h": 8, "w": 12, "x": 12, "y": 12}
      }
    ]
  }
}
```

**System Resources Dashboard:**
```json
{
  "dashboard": {
    "title": "System Resources",
    "panels": [
      {
        "title": "CPU Usage",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(container_cpu_usage_seconds_total{namespace=\"gaas-platform\"}[5m])",
            "legendFormat": "{{pod}}"
          }
        ]
      },
      {
        "title": "Memory Usage",
        "type": "graph",
        "targets": [
          {
            "expr": "container_memory_usage_bytes{namespace=\"gaas-platform\"}",
            "legendFormat": "{{pod}}"
          }
        ]
      },
      {
        "title": "Disk I/O",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(container_fs_io_time_seconds_total{namespace=\"gaas-platform\"}[5m])",
            "legendFormat": "{{pod}}"
          }
        ]
      },
      {
        "title": "Network I/O",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(container_network_transmit_bytes_total{namespace=\"gaas-platform\"}[5m])",
            "legendFormat": "{{pod}} - Transmit"
          },
          {
            "expr": "rate(container_network_receive_bytes_total{namespace=\"gaas-platform\"}[5m])",
            "legendFormat": "{{pod}} - Receive"
          }
        ]
      }
    ]
  }
}
```

---

## 告警规则

### 1. Prometheus 告警规则

**rules/gaas-alerts.yml:**
```yaml
groups:
  - name: gaas-platform
    rules:
      # 服务可用性告警
      - alert: GAASServiceDown
        expr: up{job=~"gaas-.*"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "GAAS service {{ $labels.job }} is down"
          description: "Service {{ $labels.job }} has been down for more than 1 minute"

      # 高错误率告警
      - alert: GAASHighErrorRate
        expr: |
          sum(rate(gaas_http_requests_total{status=~"5.."}[5m]))
          /
          sum(rate(gaas_http_requests_total[5m])) > 0.05
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is above 5% for more than 2 minutes"

      # 高延迟告警
      - alert: GAASHighLatency
        expr: |
          histogram_quantile(0.99,
            sum(rate(gaas_http_request_duration_seconds_bucket[5m])) by (le)
          ) > 2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency detected"
          description: "P99 latency is above 2 seconds for more than 5 minutes"

      # 数据库连接告警
      - alert: GAASDatabaseConnectionsHigh
        expr: gaas_db_connections{state="open"} > 15
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Database connections high"
          description: "Database connections are above 15 for more than 5 minutes"

      # 内存使用告警
      - alert: GAASMemoryHigh
        expr: |
          container_memory_usage_bytes{namespace="gaas-platform"}
          /
          container_spec_memory_limit_bytes{namespace="gaas-platform"} > 0.85
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage"
          description: "Memory usage is above 85% for more than 5 minutes"

      # CPU 使用告警
      - alert: GAASCPUHigh
        expr: |
          rate(container_cpu_usage_seconds_total{namespace="gaas-platform"}[5m])
          > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High CPU usage"
          description: "CPU usage is above 80% for more than 5 minutes"

      # 磁盘空间告警
      - alert: GAASDiskSpaceLow
        expr: |
          (
            node_filesystem_avail_bytes{mountpoint="/"}
            /
            node_filesystem_size_bytes{mountpoint="/"}
          ) < 0.1
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Low disk space"
          description: "Disk space is below 10% for more than 5 minutes"

      # AI Token 配额告警
      - alert: GAASTokenQuotaWarning
        expr: |
          (
            gaas_ai_tokens_consumed_total
            /
            gaas_ai_token_quota
          ) > 0.8
        for: 1h
        labels:
          severity: warning
        annotations:
          summary: "AI token quota warning"
          description: "AI token usage is above 80% of quota"

      # 活跃用户数告警
      - alert: GAASLowActiveUsers
        expr: gaas_active_users < 10
        for: 10m
        labels:
          severity: info
        annotations:
          summary: "Low active users"
          description: "Active users are below 10 for more than 10 minutes"
```

### 2. Alertmanager 配置

**alertmanager.yml:**
```yaml
global:
  smtp_smarthost: 'smtp.gmail.com:587'
  smtp_from: 'alerts@gaas-platform.io'
  smtp_auth_username: 'alerts@gaas-platform.io'
  smtp_auth_password: 'your-app-password'

templates:
  - '/etc/alertmanager/templates/*.tmpl'

route:
  receiver: 'default'
  group_by: ['alertname', 'severity']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  routes:
    - match:
        severity: critical
      receiver: 'pagerduty-critical'
      continue: true
    - match:
        severity: warning
      receiver: 'slack-warnings'
    - match:
        severity: info
      receiver: 'email-info'

receivers:
  - name: 'default'
    email_configs:
      - to: 'ops@gaas-platform.io'
        subject: 'GAAS Alert: {{ .GroupLabels.alertname }}'
        body: |
          {{ range .Alerts }}
          Alert: {{ .Annotations.summary }}
          Description: {{ .Annotations.description }}
          Severity: {{ .Labels.severity }}
          Time: {{ .StartsAt }}
          {{ end }}

  - name: 'pagerduty-critical'
    pagerduty_configs:
      - service_key: 'your-pagerduty-key'
        description: '{{ .GroupLabels.alertname }}'
        severity: critical

  - name: 'slack-warnings'
    slack_configs:
      - api_url: 'https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK'
        channel: '#gaas-alerts'
        title: 'GAAS Alert: {{ .GroupLabels.alertname }}'
        text: |
          {{ range .Alerts }}
          *Alert:* {{ .Annotations.summary }}
          *Description:* {{ .Annotations.description }}
          *Severity:* {{ .Labels.severity }}
          {{ end }}

  - name: 'email-info'
    email_configs:
      - to: 'team@gaas-platform.io'
        subject: 'GAAS Info: {{ .GroupLabels.alertname }}'

inhibit_rules:
  - source_match:
      severity: 'critical'
    target_match:
      severity: 'warning'
    equal: ['alertname', 'instance']
```

---

## 日志聚合

### 1. Loki 安装

**使用 Helm:**
```bash
helm install loki grafana/loki-stack \
  --namespace monitoring \
  --set loki.persistence.enabled=true \
  --set loki.persistence.size=50Gi \
  --set promtail.enabled=true
```

**Promtail 配置:**
```yaml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: gaas-backend
    static_configs:
      - targets:
          - localhost
        labels:
          job: gaas-backend
          __path__: /var/log/gaas/backend/*.log

  - job_name: gaas-frontend
    static_configs:
      - targets:
          - localhost
        labels:
          job: gaas-frontend
          __path__: /var/log/gaas/frontend/*.log

  - job_name: bifrost-gateway
    static_configs:
      - targets:
          - localhost
        labels:
          job: bifrost-gateway
          __path__: /var/log/gaas/bifrost/*.log
```

### 2. 应用日志配置

**Go 结构化日志:**
```go
package logger

import (
    "log/slog"
    "os"
)

func NewLogger() *slog.Logger {
    opts := &slog.HandlerOptions{
        Level: slog.LevelInfo,
    }

    handler := slog.NewJSONHandler(os.Stdout, opts)
    return slog.New(handler)
}

// 使用示例
func handleRequest(w http.ResponseWriter, r *http.Request) {
    logger.Info("request received",
        "method", r.Method,
        "path", r.URL.Path,
        "remote_addr", r.RemoteAddr,
    )
}
```

**Node.js 结构化日志:**
```javascript
const winston = require('winston');

const logger = winston.createLogger({
    level: 'info',
    format: winston.format.combine(
        winston.format.timestamp(),
        winston.format.json()
    ),
    defaultMeta: { service: 'gaas-backend' },
    transports: [
        new winston.transports.Console(),
        new winston.transports.File({ filename: '/var/log/gaas/error.log', level: 'error' }),
        new winston.transports.File({ filename: '/var/log/gaas/combined.log' })
    ]
});

// 使用示例
logger.info('Request received', {
    method: req.method,
    path: req.path,
    userId: req.user.id
});
```

---

## 链路追踪

### 1. Jaeger 安装

**使用 Helm:**
```bash
helm install jaeger jaegertracing/jaeger \
  --namespace monitoring \
  --set provisionDataStore.cassandra=false \
  --set provisionDataStore.elasticsearch=true \
  --set storage.type=elasticsearch \
  --set storage.elasticsearch.host=elasticsearch
```

**使用 Docker:**
```yaml
services:
  jaeger:
    image: jaegertracing/all-in-one:latest
    container_name: gaas-jaeger
    ports:
      - "16686:16686"
      - "14268:14268"
    environment:
      - COLLECTOR_OTLP_ENABLED=true
    networks:
      - gaas-network
```

### 2. 应用集成

**Go OpenTelemetry:**
```go
package tracing

import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

func InitTracer(serviceName string) (*sdktrace.TracerProvider, error) {
    exp, err := jaeger.New(jaeger.WithCollectorEndpoint(
        jaeger.WithEndpoint("http://jaeger:14268/api/traces"),
    ))
    if err != nil {
        return nil, err
    }

    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exp),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String(serviceName),
        )),
    )

    otel.SetTracerProvider(tp)
    return tp, nil
}

// 使用示例
func handleRequest(w http.ResponseWriter, r *http.Request) {
    ctx, span := otel.Tracer("gaas-backend").Start(r.Context(), "handleRequest")
    defer span.End()

    // 添加属性
    span.SetAttributes(
        attribute.String("http.method", r.Method),
        attribute.String("http.path", r.URL.Path),
    )

    // 业务逻辑
    processRequest(ctx, r)
}
```

**Node.js OpenTelemetry:**
```javascript
const { NodeSDK } = require('@opentelemetry/sdk-node');
const { JaegerExporter } = require('@opentelemetry/exporter-jaeger');
const { getNodeAutoInstrumentations } = require('@opentelemetry/auto-instrumentations-node');

const sdk = new NodeSDK({
    traceExporter: new JaegerExporter({
        endpoint: 'http://jaeger:14268/api/traces'
    }),
    instrumentations: [getNodeAutoInstrumentations()]
});

sdk.start();

// 优雅关闭
process.on('SIGTERM', () => {
    sdk.shutdown()
        .then(() => console.log('Tracing terminated'))
        .catch((error) => console.log('Error terminating tracing', error))
        .finally(() => process.exit(0));
});
```

---

## 性能监控

### 1. APM 工具

**使用 Elastic APM:**
```go
import (
    "go.elastic.co/apm/module/apmhttp"
    "go.elastic.co/apm/v2"
)

tracer, err := apm.NewTracer("gaas-backend", "1.0.0")
if err != nil {
    log.Fatal(err)
}

// HTTP 中间件
handler := apmhttp.Wrap(http.DefaultServeMux)
```

**使用 New Relic:**
```go
import "github.com/newrelic/go-agent/v3/newrelic"

app, err := newrelic.NewApplication(
    newrelic.ConfigAppName("GAAS Platform"),
    newrelic.ConfigLicense("your-license-key"),
)
if err != nil {
    log.Fatal(err)
}

// HTTP 中间件
handler := app.WrapHTTPHandler(http.DefaultServeMux)
```

### 2. 性能基准测试

```bash
# 使用 wrk 进行压力测试
wrk -t12 -c400 -d30s http://localhost:8080/api/v1/health

# 使用 hey 进行压力测试
hey -n 10000 -c 100 http://localhost:8080/api/v1/health

# 使用 Apache Bench
ab -n 10000 -c 100 http://localhost:8080/api/v1/health
```

### 3. 性能指标收集

```go
// 自定义性能指标
var (
    GCStats = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "gaas_gc_stats",
            Help: "Go garbage collector statistics",
        },
        []string{"type"},
    )
)

func recordGCStats() {
    var stats debug.GCStats
    debug.ReadGCStats(&stats)

    GCStats.WithLabelValues("pause_total_ns").Set(float64(stats.PauseTotal.Nanoseconds()))
    GCStats.WithLabelValues("num_gc").Set(float64(stats.NumGC))
}
```

---

**文档版本**: v1.0.0
**最后更新**: 2024-01-15
**维护者**: GAAS Platform Team
