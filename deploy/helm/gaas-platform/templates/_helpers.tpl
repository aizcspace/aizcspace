{{/* GAAS Platform 通用标签 */}}
{{- define "gaas-platform.labels" -}}
helm.sh/chart: {{ include "gaas-platform.chart" . }}
{{ include "gaas-platform.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/* 选择器标签 */}}
{{- define "gaas-platform.selectorLabels" -}}
app.kubernetes.io/name: {{ include "gaas-platform.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/* 图表名称 */}}
{{- define "gaas-platform.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* 图表全名 */}}
{{- define "gaas-platform.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/* 图表版本 */}}
{{- define "gaas-platform.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/* 服务账户名 */}}
{{- define "gaas-platform.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "gaas-platform.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/* 数据库连接字符串 */}}
{{- define "gaas-platform.databaseUrl" -}}
{{- if .Values.global.database.url }}
{{- .Values.global.database.url }}
{{- else }}
{{- printf "postgres://%s:%s@%s:%d/%s?sslmode=disable"
    .Values.global.database.username
    .Values.global.database.password
    .Values.global.database.host
    .Values.global.database.port
    .Values.global.database.name }}
{{- end }}
{{- end }}

{{/* Redis 连接字符串 */}}
{{- define "gaas-platform.redisUrl" -}}
{{- if .Values.global.redis.url }}
{{- .Values.global.redis.url }}
{{- else }}
{{- printf "redis://:%s@%s:%d"
    .Values.global.redis.password
    .Values.global.redis.host
    .Values.global.redis.port }}
{{- end }}
{{- end }}
