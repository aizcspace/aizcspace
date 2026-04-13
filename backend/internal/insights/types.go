package insights

import "time"

// Session represents an Agent usage session
type Session struct {
	ID            string     `json:"id" gorm:"primaryKey"`
	UserID        string     `json:"user_id" gorm:"index:idx_user_created"`
	Model         string     `json:"model"`
	StartedAt     time.Time  `json:"started_at"`
	EndedAt       *time.Time `json:"ended_at,omitempty"`
	TotalTokens   int64      `json:"total_tokens"`
	TotalCost     float64    `json:"total_cost"`
	Turns         int        `json:"turns"`
	ToolsUsed     string     `json:"tools_used"` // comma-separated for simplicity
	WorkbenchType string     `json:"workbench_type"`
}

// Turn represents a single interaction turn
type Turn struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	SessionID string    `json:"session_id" gorm:"index"`
	UserID    string    `json:"user_id" gorm:"index:idx_user_time"`
	TokensIn  int       `json:"tokens_in"`
	TokensOut int       `json:"tokens_out"`
	Cost      float64   `json:"cost"`
	ToolsUsed string    `json:"tools_used"` // comma-separated
	ModelUsed string    `json:"model_used"`
	Timestamp time.Time `json:"timestamp" gorm:"index:idx_user_time"`
}

// ModelBreakdown aggregates usage per model
type ModelBreakdown struct {
	Model    string  `json:"model"`
	Sessions int64   `json:"sessions"`
	Tokens   int64   `json:"tokens"`
	Cost     float64 `json:"cost"`
}

// ToolBreakdown aggregates usage per tool
type ToolBreakdown struct {
	Tool  string `json:"tool"`
	Count int64  `json:"count"`
}

// ActivityPatterns holds user activity analytics
type ActivityPatterns struct {
	CurrentStreak int    `json:"current_streak"`
	PeakHours     []int  `json:"peak_hours"`
	MostActiveDay string `json:"most_active_day"`
}

// TopSession represents a high-usage session summary
type TopSession struct {
	SessionID string  `json:"session_id"`
	Model     string  `json:"model"`
	Turns     int     `json:"turns"`
	Tokens    int64   `json:"tokens"`
	Cost      float64 `json:"cost"`
}

// Report is the comprehensive insights report
type Report struct {
	Overview         map[string]interface{} `json:"overview"`
	ModelBreakdown   []ModelBreakdown       `json:"model_breakdown"`
	ToolBreakdown    []ToolBreakdown        `json:"tool_breakdown"`
	ActivityPatterns ActivityPatterns       `json:"activity_patterns"`
	TopSessions      []TopSession           `json:"top_sessions"`
}
