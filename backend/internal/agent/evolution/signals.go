package evolution

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// 内置信号名称常量
// ---------------------------------------------------------------------------

const (
	// 错误类信号
	SignalRecurringError   = "recurring_error"    // 日志中反复出现的错误
	SignalCriticalCrash    = "critical_crash"     // 严重崩溃
	SignalPanic            = "panic"              // goroutine panic

	// 机会类信号
	SignalUserFeatureRequest = "user_feature_request" // 用户功能请求
	SignalCapabilityGap      = "capability_gap"        // 能力空缺（用户无法完成某个任务）

	// 性能类信号
	SignalPerfBottleneck        = "perf_bottleneck"          // 性能瓶颈
	SignalStableSuccessPlateau  = "stable_success_plateau"   // 稳定的成功高原（适合优化）
	SignalHighLatency            = "high_latency"             // 高延迟
	SignalResourceExhaustion     = "resource_exhaustion"      // 资源耗尽

	// 前缀：带标签的错误信号（如 errsig:connection_timeout）
	SignalPrefixError = "errsig:"
)

// errTagPattern 匹配日志中的 errsig: 标签
var errTagPattern = regexp.MustCompile(`errsig:(\S+)`)

// logErrorPattern 匹配常见错误日志行
var logErrorPattern = regexp.MustCompile(`(?i)(error|panic|fatal|crash|exception|timeout|refused|unavailable)`)

// ---------------------------------------------------------------------------
// SignalExtractor 信号提取器
// ---------------------------------------------------------------------------

// LogEntry 代表一条已解析的日志条目
type LogEntry struct {
	Level     string
	Message   string
	AgentID   string
	Timestamp time.Time
	RawLine   string
}

// SignalExtractorConfig 提取器配置
type SignalExtractorConfig struct {
	// WindowSec 提取时间窗口（秒）
	WindowSec int
	// MinFrequency 触发信号的最低出现频次
	MinFrequency int
	// MaxSignals 每次提取最多返回的信号数
	MaxSignals int
}

// DefaultSignalExtractorConfig 默认配置
func DefaultSignalExtractorConfig() SignalExtractorConfig {
	return SignalExtractorConfig{
		WindowSec:    3600,
		MinFrequency: 3,
		MaxSignals:   20,
	}
}

// SignalExtractor 从多个数据源提取进化信号
type SignalExtractor struct {
	cfg    SignalExtractorConfig
	logger *slog.Logger
}

// NewSignalExtractor 创建信号提取器
func NewSignalExtractor(cfg SignalExtractorConfig, logger *slog.Logger) *SignalExtractor {
	if logger == nil {
		logger = slog.Default()
	}
	return &SignalExtractor{cfg: cfg, logger: logger}
}

// Extract 从所有来源提取信号，返回去重、排序后的信号列表
func (e *SignalExtractor) Extract(
	ctx context.Context,
	agentID, userID string,
	logContent string,
	userFeedbacks []string,
	metrics map[string]float64,
) []Signal {
	var signals []Signal

	signals = append(signals, e.extractFromLogs(ctx, agentID, userID, logContent)...)
	signals = append(signals, e.extractFromUserFeedback(ctx, agentID, userID, userFeedbacks)...)
	signals = append(signals, e.extractFromMetrics(ctx, agentID, userID, metrics)...)

	deduped := e.deduplicateAndRank(signals)
	if len(deduped) > e.cfg.MaxSignals {
		deduped = deduped[:e.cfg.MaxSignals]
	}

	e.logger.InfoContext(ctx, "signals extracted",
		"agent_id", agentID,
		"total", len(deduped),
	)
	return deduped
}

// ---------------------------------------------------------------------------
// 私有方法：各数据源提取
// ---------------------------------------------------------------------------

// extractFromLogs 从日志文本中提取错误信号
func (e *SignalExtractor) extractFromLogs(
	_ context.Context,
	agentID, userID string,
	logContent string,
) []Signal {
	if logContent == "" {
		return nil
	}

	// 统计 errsig: 标签出现次数
	tagFreq := make(map[string]int)
	// 统计普通错误关键词出现次数
	errLineCount := 0

	scanner := bufio.NewScanner(strings.NewReader(logContent))
	cutoff := time.Now().Add(-time.Duration(e.cfg.WindowSec) * time.Second)
	_ = cutoff // 生产中应解析时间戳过滤

	for scanner.Scan() {
		line := scanner.Text()

		// 匹配 errsig: 标签
		for _, match := range errTagPattern.FindAllStringSubmatch(line, -1) {
			tag := SignalPrefixError + match[1]
			tagFreq[tag]++
		}

		// 匹配普通错误行
		if logErrorPattern.MatchString(line) {
			errLineCount++
		}
	}

	var signals []Signal

	// 将频次超过阈值的 errsig 标签转换为信号
	for tag, freq := range tagFreq {
		if freq >= e.cfg.MinFrequency {
			signals = append(signals, Signal{
				Name:      SignalRecurringError,
				Source:    SignalSourceLog,
				Severity:  severityFromFreq(freq),
				RawTag:    tag,
				Frequency: freq,
				AgentID:   agentID,
				UserID:    userID,
				Payload: map[string]interface{}{
					"tag":   tag,
					"count": freq,
				},
				Timestamp: time.Now(),
			})
		}
	}

	// 普通错误行聚合为 recurring_error
	if errLineCount >= e.cfg.MinFrequency {
		signals = append(signals, Signal{
			Name:      SignalRecurringError,
			Source:    SignalSourceLog,
			Severity:  severityFromFreq(errLineCount),
			Frequency: errLineCount,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"error_line_count": errLineCount,
			},
			Timestamp: time.Now(),
		})
	}

	return signals
}

// extractFromUserFeedback 从用户反馈文本中提取机会信号
func (e *SignalExtractor) extractFromUserFeedback(
	_ context.Context,
	agentID, userID string,
	feedbacks []string,
) []Signal {
	if len(feedbacks) == 0 {
		return nil
	}

	featureKeywords := []string{
		"need", "want", "wish", "should", "could you", "please add",
		"feature request", "missing", "would be great",
	}
	gapKeywords := []string{
		"can't", "cannot", "doesn't work", "failed", "not working",
		"unable to", "broken", "impossible",
	}

	featureCount := 0
	gapCount := 0

	for _, fb := range feedbacks {
		lower := strings.ToLower(fb)
		for _, kw := range featureKeywords {
			if strings.Contains(lower, kw) {
				featureCount++
				break
			}
		}
		for _, kw := range gapKeywords {
			if strings.Contains(lower, kw) {
				gapCount++
				break
			}
		}
	}

	var signals []Signal

	if featureCount >= e.cfg.MinFrequency {
		signals = append(signals, Signal{
			Name:      SignalUserFeatureRequest,
			Source:    SignalSourceUser,
			Severity:  SignalSeverityMedium,
			Frequency: featureCount,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"feedback_count":  len(feedbacks),
				"feature_matches": featureCount,
			},
			Timestamp: time.Now(),
		})
	}

	if gapCount >= e.cfg.MinFrequency {
		signals = append(signals, Signal{
			Name:      SignalCapabilityGap,
			Source:    SignalSourceUser,
			Severity:  SignalSeverityHigh,
			Frequency: gapCount,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"feedback_count": len(feedbacks),
				"gap_matches":    gapCount,
			},
			Timestamp: time.Now(),
		})
	}

	return signals
}

// extractFromMetrics 从监控指标中提取性能信号
func (e *SignalExtractor) extractFromMetrics(
	_ context.Context,
	agentID, userID string,
	metrics map[string]float64,
) []Signal {
	if len(metrics) == 0 {
		return nil
	}

	var signals []Signal

	// 延迟指标（毫秒）
	if p99, ok := metrics["latency_p99_ms"]; ok && p99 > 500 {
		signals = append(signals, Signal{
			Name:      SignalHighLatency,
			Source:    SignalSourceMetric,
			Severity:  severityFromLatency(p99),
			Frequency: 1,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"latency_p99_ms": p99,
			},
			Timestamp: time.Now(),
		})
	}

	// 性能瓶颈
	if cpu, ok := metrics["cpu_percent"]; ok && cpu > 85 {
		signals = append(signals, Signal{
			Name:      SignalPerfBottleneck,
			Source:    SignalSourceMetric,
			Severity:  SignalSeverityHigh,
			Frequency: 1,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"cpu_percent": cpu,
			},
			Timestamp: time.Now(),
		})
	}

	// 稳定成功高原（适合引入优化）
	if sr, ok := metrics["success_rate"]; ok && sr > 0.95 {
		if count, ok2 := metrics["total_requests"]; ok2 && count > 100 {
			signals = append(signals, Signal{
				Name:      SignalStableSuccessPlateau,
				Source:    SignalSourceMetric,
				Severity:  SignalSeverityLow,
				Frequency: 1,
				AgentID:   agentID,
				UserID:    userID,
				Payload: map[string]interface{}{
					"success_rate":   sr,
					"total_requests": count,
				},
				Timestamp: time.Now(),
			})
		}
	}

	// 资源耗尽
	if mem, ok := metrics["memory_percent"]; ok && mem > 90 {
		signals = append(signals, Signal{
			Name:      SignalResourceExhaustion,
			Source:    SignalSourceMetric,
			Severity:  SignalSeverityCritical,
			Frequency: 1,
			AgentID:   agentID,
			UserID:    userID,
			Payload: map[string]interface{}{
				"memory_percent": mem,
			},
			Timestamp: time.Now(),
		})
	}

	return signals
}

// ---------------------------------------------------------------------------
// 去重与排名
// ---------------------------------------------------------------------------

// deduplicateAndRank 对信号去重（按 Name+RawTag 合并）并按优先级排序
func (e *SignalExtractor) deduplicateAndRank(signals []Signal) []Signal {
	type key struct{ name, tag string }
	merged := make(map[key]*Signal)

	for i := range signals {
		s := &signals[i]
		k := key{name: s.Name, tag: s.RawTag}
		if existing, ok := merged[k]; ok {
			// 合并：累加频次，取最高严重度
			existing.Frequency += s.Frequency
			if compareSeverity(s.Severity, existing.Severity) > 0 {
				existing.Severity = s.Severity
			}
		} else {
			cp := *s
			merged[k] = &cp
		}
	}

	result := make([]Signal, 0, len(merged))
	for _, s := range merged {
		result = append(result, *s)
	}

	// 按优先级排序：severity DESC, frequency DESC
	sort.Slice(result, func(i, j int) bool {
		si := compareSeverity(result[i].Severity, result[j].Severity)
		if si != 0 {
			return si > 0
		}
		return result[i].Frequency > result[j].Frequency
	})

	return result
}

// ---------------------------------------------------------------------------
// 辅助函数
// ---------------------------------------------------------------------------

// severityFromFreq 根据出现频次推断严重程度
func severityFromFreq(freq int) SignalSeverity {
	switch {
	case freq >= 50:
		return SignalSeverityCritical
	case freq >= 20:
		return SignalSeverityHigh
	case freq >= 5:
		return SignalSeverityMedium
	default:
		return SignalSeverityLow
	}
}

// severityFromLatency 根据延迟推断严重程度
func severityFromLatency(ms float64) SignalSeverity {
	switch {
	case ms > 2000:
		return SignalSeverityCritical
	case ms > 1000:
		return SignalSeverityHigh
	case ms > 500:
		return SignalSeverityMedium
	default:
		return SignalSeverityLow
	}
}

// compareSeverity 比较两个严重程度，返回正数表示 a > b
func compareSeverity(a, b SignalSeverity) int {
	order := map[SignalSeverity]int{
		SignalSeverityLow:      0,
		SignalSeverityMedium:   1,
		SignalSeverityHigh:     2,
		SignalSeverityCritical: 3,
	}
	return order[a] - order[b]
}

// SignalNames 返回信号列表的名称切片（用于 Gene 匹配）
func SignalNames(signals []Signal) []string {
	seen := make(map[string]struct{})
	names := make([]string, 0, len(signals))
	for _, s := range signals {
		name := s.Name
		if s.RawTag != "" {
			name = fmt.Sprintf("%s[%s]", s.Name, s.RawTag)
		}
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	return names
}
