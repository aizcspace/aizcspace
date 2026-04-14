package scheduler

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Schedule represents a parsed cron schedule
type Schedule struct {
	Minutes     []int
	Hours       []int
	DaysOfMonth []int
	Months      []int
	DaysOfWeek  []int
	Expression  string
}

// CronParser Cron 表达式解析器
type CronParser struct{}

// NewCronParser 创建 Cron 解析器
func NewCronParser() *CronParser {
	return &CronParser{}
}

// Parse 解析 Cron 表达式（5字段标准格式）
func (c *CronParser) Parse(expr string) (*Schedule, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("empty cron expression")
	}

	// Handle common aliases
	if alias, ok := CommonExpressions[expr]; ok {
		expr = alias
	}

	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("invalid cron expression: expected 5 fields, got %d", len(fields))
	}

	minutes, err := parseCronField(fields[0], 0, 59)
	if err != nil {
		return nil, fmt.Errorf("invalid minute field: %w", err)
	}
	hours, err := parseCronField(fields[1], 0, 23)
	if err != nil {
		return nil, fmt.Errorf("invalid hour field: %w", err)
	}
	daysOfMonth, err := parseCronField(fields[2], 1, 31)
	if err != nil {
		return nil, fmt.Errorf("invalid day-of-month field: %w", err)
	}
	months, err := parseCronField(fields[3], 1, 12)
	if err != nil {
		return nil, fmt.Errorf("invalid month field: %w", err)
	}
	daysOfWeek, err := parseCronField(fields[4], 0, 6)
	if err != nil {
		return nil, fmt.Errorf("invalid day-of-week field: %w", err)
	}

	return &Schedule{
		Minutes:     minutes,
		Hours:       hours,
		DaysOfMonth: daysOfMonth,
		Months:      months,
		DaysOfWeek:  daysOfWeek,
		Expression:  expr,
	}, nil
}

// parseCronField parses a single cron field and returns all matching values
func parseCronField(field string, min, max int) ([]int, error) {
	if field == "*" {
		result := make([]int, max-min+1)
		for i := min; i <= max; i++ {
			result[i-min] = i
		}
		return result, nil
	}

	// Handle step syntax: */5 or 1-10/2
	if strings.Contains(field, "/") {
		parts := strings.Split(field, "/")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid step syntax")
		}
		step, err := strconv.Atoi(parts[1])
		if err != nil || step <= 0 {
			return nil, fmt.Errorf("invalid step value")
		}
		base := parts[0]
		if base == "*" {
			base = fmt.Sprintf("%d-%d", min, max)
		}
		values, err := parseRange(base, min, max)
		if err != nil {
			return nil, err
		}
		var result []int
		for i, v := range values {
			if i%step == 0 {
				result = append(result, v)
			}
		}
		return result, nil
	}

	// Handle list syntax: 1,2,3 or 1-5,10
	if strings.Contains(field, ",") {
		items := strings.Split(field, ",")
		resultMap := make(map[int]bool)
		for _, item := range items {
			values, err := parseRange(strings.TrimSpace(item), min, max)
			if err != nil {
				return nil, err
			}
			for _, v := range values {
				resultMap[v] = true
			}
		}
		result := make([]int, 0, len(resultMap))
		for v := range resultMap {
			result = append(result, v)
		}
		sortInts(result)
		return result, nil
	}

	// Single value or range
	return parseRange(field, min, max)
}

// parseRange parses a single value or a range like "1-5"
func parseRange(field string, min, max int) ([]int, error) {
	if strings.Contains(field, "-") {
		parts := strings.Split(field, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid range")
		}
		start, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("invalid range start")
		}
		end, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid range end")
		}
		if start < min || end > max || start > end {
			return nil, fmt.Errorf("range out of bounds")
		}
		result := make([]int, end-start+1)
		for i := start; i <= end; i++ {
			result[i-start] = i
		}
		return result, nil
	}

	val, err := strconv.Atoi(field)
	if err != nil {
		return nil, fmt.Errorf("invalid value")
	}
	if val < min || val > max {
		return nil, fmt.Errorf("value out of bounds")
	}
	return []int{val}, nil
}

func sortInts(a []int) {
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			if a[i] > a[j] {
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}

// Validate 验证 Cron 表达式
func (c *CronParser) Validate(expr string) error {
	_, err := c.Parse(expr)
	return err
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

// NextRun calculates the next scheduled run time after the given time
func (s *Schedule) NextRun(after time.Time) time.Time {
	// Start from the next minute
	t := after.Truncate(time.Minute).Add(time.Minute)
	for i := 0; i < 366*24*60; i++ {
		if s.matches(t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}
}

// matches checks if the given time matches this schedule
func (s *Schedule) matches(t time.Time) bool {
	if !containsInt(s.Minutes, t.Minute()) {
		return false
	}
	if !containsInt(s.Hours, t.Hour()) {
		return false
	}
	if !containsInt(s.DaysOfMonth, t.Day()) {
		return false
	}
	if !containsInt(s.Months, int(t.Month())) {
		return false
	}
	if !containsInt(s.DaysOfWeek, int(t.Weekday())) {
		return false
	}
	return true
}

func containsInt(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}
