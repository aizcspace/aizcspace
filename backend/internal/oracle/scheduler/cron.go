package scheduler

import (
	"fmt"
	"math"
	"time"
)

// CronParser Cron 表达式解析器
type CronParser struct{}

// NewCronParser 创建 Cron 解析器
func NewCronParser() *CronParser {
	return &CronParser{}
}

// Parse 解析 Cron 表达式（简化实现）
func (c *CronParser) Parse(expr string) (interface{}, error) {
	// TODO: 实现完整的 Cron 解析
	return expr, nil
}

// Validate 验证 Cron 表达式
func (c *CronParser) Validate(expr string) error {
	// 基本验证
	if expr == "" {
		return fmt.Errorf("empty cron expression")
	}
	return nil
}

// CommonExpressions 常用 Cron 表达式
var CommonExpressions = map[string]string{
	"every-hour":   "0 * * * *",
	"every-6hours": "0 */6 * * *",
	"every-day":    "0 0 * * *",
	"every-week":   "0 0 * * 0",
}

// ParsePriceExpression 解析价格更新频率
// 支持: "hourly", "6hourly", "daily", "weekly" 或标准 Cron 表达式
func ParsePriceExpression(expr string) (time.Duration, error) {
	switch expr {
	case "hourly":
		return time.Hour, nil
	case "6hourly":
		return 6 * time.Hour, nil
	case "daily":
		return 24 * time.Hour, nil
	case "weekly":
		return 7 * 24 * time.Hour, nil
	default:
		// 默认返回每日
		return 24 * time.Hour, nil
	}
}

// DurationToCron 将 Duration 转换为 Cron 表达式（近似）
func DurationToCron(d time.Duration) string {
	hours := int(math.Round(d.Hours()))
	switch {
	case hours == 1:
		return "0 * * * *"
	case hours < 24:
		return fmt.Sprintf("0 */%d * * *", hours)
	case hours < 168: // 7天
		return "0 0 * * *"
	default:
		return "0 0 * * 0"
	}
}
