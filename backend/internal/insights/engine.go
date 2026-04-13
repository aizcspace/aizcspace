// Package insights provides usage analytics for AIZC Coder and cloud Agents.
package insights

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Engine computes and retrieves usage insights
type Engine struct {
	db *gorm.DB
}

// NewEngine creates a new insights engine
func NewEngine(db *gorm.DB) *Engine {
	return &Engine{db: db}
}

// AutoMigrate runs schema migrations for insights tables
func (e *Engine) AutoMigrate() error {
	return e.db.AutoMigrate(&Session{}, &Turn{})
}

// RecordSession logs the start of a session
func (e *Engine) RecordSession(ctx context.Context, sess *Session) error {
	return e.db.WithContext(ctx).Create(sess).Error
}

// EndSession marks a session as ended
func (e *Engine) EndSession(ctx context.Context, sessionID string) error {
	now := time.Now()
	return e.db.WithContext(ctx).Model(&Session{}).
		Where("id = ?", sessionID).
		Update("ended_at", &now).Error
}

// RecordTurn logs a single turn
func (e *Engine) RecordTurn(ctx context.Context, turn *Turn) error {
	if err := e.db.WithContext(ctx).Create(turn).Error; err != nil {
		return err
	}
	// Update session aggregates
	return e.db.WithContext(ctx).Exec(`
		UPDATE sessions
		SET total_tokens = total_tokens + ?,
		    total_cost = total_cost + ?,
		    turns = turns + 1
		WHERE id = ?
	`, turn.TokensIn+turn.TokensOut, turn.Cost, turn.SessionID).Error
}

// GenerateReport builds a comprehensive insights report for a user
func (e *Engine) GenerateReport(ctx context.Context, userID string, days int) (*Report, error) {
	since := time.Now().AddDate(0, 0, -days)

	var sessions []Session
	if err := e.db.WithContext(ctx).
		Where("user_id = ? AND started_at >= ?", userID, since).
		Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("fetch sessions: %w", err)
	}

	if len(sessions) == 0 {
		return &Report{
			Overview:         map[string]interface{}{},
			ModelBreakdown:   []ModelBreakdown{},
			ToolBreakdown:    []ToolBreakdown{},
			ActivityPatterns: ActivityPatterns{},
			TopSessions:      []TopSession{},
		}, nil
	}

	overview, err := e.computeOverview(ctx, userID, since)
	if err != nil {
		return nil, err
	}
	modelBreakdown, err := e.computeModelBreakdown(ctx, userID, since)
	if err != nil {
		return nil, err
	}
	toolBreakdown, err := e.computeToolBreakdown(ctx, userID, since)
	if err != nil {
		return nil, err
	}
	activity, err := e.computeActivityPatterns(ctx, userID, since)
	if err != nil {
		return nil, err
	}
	topSessions, err := e.computeTopSessions(ctx, userID, since)
	if err != nil {
		return nil, err
	}

	return &Report{
		Overview:         overview,
		ModelBreakdown:   modelBreakdown,
		ToolBreakdown:    toolBreakdown,
		ActivityPatterns: *activity,
		TopSessions:      topSessions,
	}, nil
}

func (e *Engine) computeOverview(ctx context.Context, userID string, since time.Time) (map[string]interface{}, error) {
	type Result struct {
		TotalSessions int64
		TotalTokens   int64
		TotalCost     float64
		AvgTurns      float64
	}
	var r Result
	if err := e.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) AS total_sessions,
			COALESCE(SUM(total_tokens), 0) AS total_tokens,
			COALESCE(SUM(total_cost), 0) AS total_cost,
			COALESCE(AVG(turns), 0) AS avg_turns
		FROM sessions
		WHERE user_id = ? AND started_at >= ?
	`, userID, since).Scan(&r).Error; err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"total_sessions":     r.TotalSessions,
		"total_tokens":       r.TotalTokens,
		"total_cost":         r.TotalCost,
		"avg_session_length": r.AvgTurns,
	}, nil
}

func (e *Engine) computeModelBreakdown(ctx context.Context, userID string, since time.Time) ([]ModelBreakdown, error) {
	var rows []ModelBreakdown
	err := e.db.WithContext(ctx).Raw(`
		SELECT
			model AS model,
			COUNT(*) AS sessions,
			COALESCE(SUM(total_tokens), 0) AS tokens,
			COALESCE(SUM(total_cost), 0) AS cost
		FROM sessions
		WHERE user_id = ? AND started_at >= ?
		GROUP BY model
		ORDER BY tokens DESC
	`, userID, since).Scan(&rows).Error
	return rows, err
}

func (e *Engine) computeToolBreakdown(ctx context.Context, userID string, since time.Time) ([]ToolBreakdown, error) {
	var turns []Turn
	if err := e.db.WithContext(ctx).Where("user_id = ? AND timestamp >= ?", userID, since).Find(&turns).Error; err != nil {
		return nil, err
	}
	counts := map[string]int64{}
	for _, t := range turns {
		for _, tool := range strings.Split(t.ToolsUsed, ",") {
			tool = strings.TrimSpace(tool)
			if tool != "" {
				counts[tool]++
			}
		}
	}
	var result []ToolBreakdown
	for tool, count := range counts {
		result = append(result, ToolBreakdown{Tool: tool, Count: count})
	}
	return result, nil
}

func (e *Engine) computeActivityPatterns(ctx context.Context, userID string, since time.Time) (*ActivityPatterns, error) {
	var sessions []Session
	if err := e.db.WithContext(ctx).
		Where("user_id = ? AND started_at >= ?", userID, since).
		Order("started_at ASC").
		Find(&sessions).Error; err != nil {
		return nil, err
	}

	streak := calculateStreak(sessions)
	peakHours := peakHours(sessions)
	mostActiveDay := mostActiveDay(sessions)

	return &ActivityPatterns{
		CurrentStreak: streak,
		PeakHours:     peakHours,
		MostActiveDay: mostActiveDay,
	}, nil
}

func (e *Engine) computeTopSessions(ctx context.Context, userID string, since time.Time) ([]TopSession, error) {
	var rows []TopSession
	err := e.db.WithContext(ctx).Raw(`
		SELECT
			id AS session_id,
			model,
			turns,
			total_tokens AS tokens,
			total_cost AS cost
		FROM sessions
		WHERE user_id = ? AND started_at >= ?
		ORDER BY total_tokens DESC
		LIMIT 5
	`, userID, since).Scan(&rows).Error
	return rows, err
}

func calculateStreak(sessions []Session) int {
	if len(sessions) == 0 {
		return 0
	}
	seen := map[string]struct{}{}
	var dates []string
	for _, s := range sessions {
		d := s.StartedAt.Format("2006-01-02")
		if _, ok := seen[d]; !ok {
			seen[d] = struct{}{}
			dates = append(dates, d)
		}
	}
	if len(dates) == 0 {
		return 0
	}
	last, _ := time.Parse("2006-01-02", dates[len(dates)-1])
	today := time.Now().Truncate(24 * time.Hour)
	yesterday := today.Add(-24 * time.Hour)
	if !last.Equal(today) && !last.Equal(yesterday) {
		return 0
	}
	streak := 1
	for i := len(dates) - 1; i > 0; i-- {
		curr, _ := time.Parse("2006-01-02", dates[i])
		prev, _ := time.Parse("2006-01-02", dates[i-1])
		if curr.Sub(prev) == 24*time.Hour {
			streak++
		} else {
			break
		}
	}
	return streak
}

func peakHours(sessions []Session) []int {
	hours := map[int]int64{}
	for _, s := range sessions {
		hours[s.StartedAt.Hour()]++
	}
	type pair struct {
		h     int
		count int64
	}
	var pairs []pair
	for h, c := range hours {
		pairs = append(pairs, pair{h, c})
	}
	for i := 0; i < len(pairs)-1; i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[i].count < pairs[j].count {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}
	var result []int
	for i := 0; i < 3 && i < len(pairs); i++ {
		result = append(result, pairs[i].h)
	}
	return result
}

func mostActiveDay(sessions []Session) string {
	days := map[string]int64{}
	for _, s := range sessions {
		days[s.StartedAt.Weekday().String()]++
	}
	var maxDay string
	var maxCount int64
	for d, c := range days {
		if c > maxCount {
			maxCount = c
			maxDay = d
		}
	}
	if maxDay == "" {
		return "N/A"
	}
	return maxDay
}

// CostFromModel estimates cost from model and tokens for telemetry purposes
func CostFromModel(model string, tokensIn, tokensOut int) float64 {
	// Simple per-million-token estimates
	prices := map[string]float64{
		"claude-opus-4-6": 15.0,
		"kimi-k2.5":       3.0,
		"deepseek-v3.2":   0.5,
		"glm-4.7":         1.0,
		"qwen-3.5-35b":    0.2,
		"gemma-3-27b":     0.1,
	}
	price, ok := prices[model]
	if !ok {
		price = 1.0
	}
	total := float64(tokensIn+tokensOut) * price / 1_000_000
	rounded, _ := strconv.ParseFloat(fmt.Sprintf("%.6f", total), 64)
	return rounded
}
