// Package reputation provides ranking functionality for miner v2
package reputation

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"gorm.io/gorm"
)

// RankingManager manages miner rankings
type RankingManager struct {
	db *gorm.DB

	mu       sync.RWMutex
	rankings map[string]*Ranking // category -> ranking
}

// NewRankingManager creates a new ranking manager
func NewRankingManager(db *gorm.DB) *RankingManager {
	return &RankingManager{
		db:       db,
		rankings: make(map[string]*Ranking),
	}
}

// Ranking represents a ranking list
type Ranking struct {
	Category    string          `json:"category"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Entries     []*RankingEntry `json:"entries"`
}

// RankingEntry represents a single ranking entry
type RankingEntry struct {
	Rank          int     `json:"rank"`
	MinerID       string  `json:"miner_id"`
	MinerName     string  `json:"miner_name"`
	Score         float64 `json:"score"`
	Value         float64 `json:"value"` // The metric being ranked (earnings, tasks, etc.)
	Change        int     `json:"change"` // Change in rank since last update
	PreviousRank  int     `json:"previous_rank"`
}

// RankingCategory represents different ranking categories
type RankingCategory string

const (
	// RankingCategoryReputation ranks by reputation score
	RankingCategoryReputation RankingCategory = "reputation"
	// RankingCategoryEarnings ranks by total earnings
	RankingCategoryEarnings RankingCategory = "earnings"
	// RankingCategoryTasks ranks by total tasks completed
	RankingCategoryTasks RankingCategory = "tasks"
	// RankingCategorySuccessRate ranks by success rate
	RankingCategorySuccessRate RankingCategory = "success_rate"
	// RankingCategoryUptime ranks by uptime
	RankingCategoryUptime RankingCategory = "uptime"
	// RankingCategoryLatency ranks by lowest latency
	RankingCategoryLatency RankingCategory = "latency"
)

// UpdateRankings updates all rankings
func (rm *RankingManager) UpdateRankings() error {
	categories := []RankingCategory{
		RankingCategoryReputation,
		RankingCategoryEarnings,
		RankingCategoryTasks,
		RankingCategorySuccessRate,
		RankingCategoryUptime,
	}

	for _, category := range categories {
		if err := rm.UpdateRanking(category); err != nil {
			return err
		}
	}

	return nil
}

// UpdateRanking updates a specific ranking
func (rm *RankingManager) UpdateRanking(category RankingCategory) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	// Get existing ranking for change calculation
	existingRanking, hasExisting := rm.rankings[string(category)]
	previousRanks := make(map[string]int)
	if hasExisting {
		for _, entry := range existingRanking.Entries {
			previousRanks[entry.MinerID] = entry.Rank
		}
	}

	// Fetch data based on category
	entries, err := rm.fetchRankingData(category)
	if err != nil {
		return err
	}

	// Calculate ranks and changes
	for i, entry := range entries {
		entry.Rank = i + 1
		if prevRank, ok := previousRanks[entry.MinerID]; ok {
			entry.PreviousRank = prevRank
			entry.Change = prevRank - entry.Rank
		} else {
			entry.PreviousRank = 0
			entry.Change = 0
		}
	}

	rm.rankings[string(category)] = &Ranking{
		Category:  string(category),
		UpdatedAt: time.Now(),
		Entries:   entries,
	}

	return nil
}

// fetchRankingData fetches data for ranking
func (rm *RankingManager) fetchRankingData(category RankingCategory) ([]*RankingEntry, error) {
	switch category {
	case RankingCategoryReputation:
		return rm.fetchReputationRanking()
	case RankingCategoryEarnings:
		return rm.fetchEarningsRanking()
	case RankingCategoryTasks:
		return rm.fetchTasksRanking()
	case RankingCategorySuccessRate:
		return rm.fetchSuccessRateRanking()
	case RankingCategoryUptime:
		return rm.fetchUptimeRanking()
	default:
		return []*RankingEntry{}, nil
	}
}

// fetchReputationRanking fetches reputation ranking
func (rm *RankingManager) fetchReputationRanking() ([]*RankingEntry, error) {
	var scores []ReputationScore
	err := rm.db.Order("score DESC").Limit(100).Find(&scores).Error
	if err != nil {
		return nil, err
	}

	entries := make([]*RankingEntry, len(scores))
	for i, s := range scores {
		entries[i] = &RankingEntry{
			MinerID: s.MinerID,
			Score:   s.Score,
			Value:   s.Score,
		}
	}

	return entries, nil
}

// fetchEarningsRanking fetches earnings ranking
func (rm *RankingManager) fetchEarningsRanking() ([]*RankingEntry, error) {
	// This would query from the earnings module
	// For now, return empty
	return []*RankingEntry{}, nil
}

// fetchTasksRanking fetches tasks ranking
func (rm *RankingManager) fetchTasksRanking() ([]*RankingEntry, error) {
	// This would query from the miners table
	// For now, return empty
	return []*RankingEntry{}, nil
}

// fetchSuccessRateRanking fetches success rate ranking
func (rm *RankingManager) fetchSuccessRateRanking() ([]*RankingEntry, error) {
	// This would query from the miners table
	// For now, return empty
	return []*RankingEntry{}, nil
}

// fetchUptimeRanking fetches uptime ranking
func (rm *RankingManager) fetchUptimeRanking() ([]*RankingEntry, error) {
	// This would query from the miners table
	// For now, return empty
	return []*RankingEntry{}, nil
}

// GetRanking returns the ranking for a category
func (rm *RankingManager) GetRanking(category string) (*Ranking, error) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	ranking, ok := rm.rankings[category]
	if !ok {
		return nil, fmt.Errorf("ranking not found for category: %s", category)
	}

	return ranking, nil
}

// GetAllRankings returns all rankings
func (rm *RankingManager) GetAllRankings() map[string]*Ranking {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	rankings := make(map[string]*Ranking)
	for k, v := range rm.rankings {
		rankings[k] = v
	}

	return rankings
}

// GetTopMiners returns top miners for a category
func (rm *RankingManager) GetTopMiners(category string, limit int) ([]*RankingEntry, error) {
	ranking, err := rm.GetRanking(category)
	if err != nil {
		return nil, err
	}

	if limit > len(ranking.Entries) {
		limit = len(ranking.Entries)
	}

	return ranking.Entries[:limit], nil
}

// GetMinerRank returns the rank of a specific miner
func (rm *RankingManager) GetMinerRank(minerID string, category string) (*RankingEntry, error) {
	ranking, err := rm.GetRanking(category)
	if err != nil {
		return nil, err
	}

	for _, entry := range ranking.Entries {
		if entry.MinerID == minerID {
			return entry, nil
		}
	}

	return nil, fmt.Errorf("miner not found in ranking")
}

// GetRankingsForMiner returns all rankings for a miner
func (rm *RankingManager) GetRankingsForMiner(minerID string) map[string]*RankingEntry {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	rankings := make(map[string]*RankingEntry)
	for category, ranking := range rm.rankings {
		for _, entry := range ranking.Entries {
			if entry.MinerID == minerID {
				rankings[category] = entry
				break
			}
		}
	}

	return rankings
}

// RankChange represents a change in ranking
type RankChange struct {
	MinerID      string `json:"miner_id"`
	Category     string `json:"category"`
	OldRank      int    `json:"old_rank"`
	NewRank      int    `json:"new_rank"`
	RankChange   int    `json:"rank_change"`
	ChangePercent float64 `json:"change_percent"`
}

// GetRankChanges returns rank changes between updates
func (rm *RankingManager) GetRankChanges(category string) ([]*RankChange, error) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	ranking, ok := rm.rankings[category]
	if !ok {
		return nil, fmt.Errorf("ranking not found")
	}

	changes := make([]*RankChange, 0)
	for _, entry := range ranking.Entries {
		if entry.Change != 0 {
			changes = append(changes, &RankChange{
				MinerID:    entry.MinerID,
				Category:   category,
				OldRank:    entry.PreviousRank,
				NewRank:    entry.Rank,
				RankChange: entry.Change,
			})
		}
	}

	return changes, nil
}

// SearchRankings searches for miners in rankings
func (rm *RankingManager) SearchRankings(query string, limit int) []*RankingEntry {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	results := make([]*RankingEntry, 0)

	for _, ranking := range rm.rankings {
		for _, entry := range ranking.Entries {
			if entry.MinerID == query || entry.MinerName == query {
				results = append(results, entry)
				if len(results) >= limit {
					return results
				}
			}
		}
	}

	return results
}

// RankingStats represents statistics about rankings
type RankingStats struct {
	TotalCategories int                `json:"total_categories"`
	TotalMiners     int                `json:"total_miners"`
	TopMinersByCategory map[string]string `json:"top_miners_by_category"`
}

// GetStats returns ranking statistics
func (rm *RankingManager) GetStats() *RankingStats {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	stats := &RankingStats{
		TotalCategories:     len(rm.rankings),
		TopMinersByCategory: make(map[string]string),
	}

	uniqueMiners := make(map[string]bool)
	for category, ranking := range rm.rankings {
		for _, entry := range ranking.Entries {
			uniqueMiners[entry.MinerID] = true
		}

		// Get top miner for this category
		if len(ranking.Entries) > 0 {
			stats.TopMinersByCategory[category] = ranking.Entries[0].MinerID
		}
	}

	stats.TotalMiners = len(uniqueMiners)

	return stats
}

// TrendingMiner represents a trending miner
type TrendingMiner struct {
	MinerID    string  `json:"miner_id"`
	RankChange int     `json:"rank_change"`
	Category   string  `json:"category"`
}

// GetTrending returns trending miners (biggest positive rank changes)
func (rm *RankingManager) GetTrending(limit int) []*TrendingMiner {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	allChanges := make([]*TrendingMiner, 0)

	for category, ranking := range rm.rankings {
		for _, entry := range ranking.Entries {
			if entry.Change > 0 {
				allChanges = append(allChanges, &TrendingMiner{
					MinerID:    entry.MinerID,
					RankChange: entry.Change,
					Category:   category,
				})
			}
		}
	}

	// Sort by rank change (descending)
	sort.Slice(allChanges, func(i, j int) bool {
		return allChanges[i].RankChange > allChanges[j].RankChange
	})

	if len(allChanges) > limit {
		return allChanges[:limit]
	}

	return allChanges
}

// Leaderboard represents a leaderboard for display
type Leaderboard struct {
	Category    string             `json:"category"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Entries     []*LeaderboardEntry `json:"entries"`
}

// LeaderboardEntry represents a leaderboard entry with display info
type LeaderboardEntry struct {
	Rank         int     `json:"rank"`
	MinerID      string  `json:"miner_id"`
	MinerName    string  `json:"miner_name"`
	AvatarURL    string  `json:"avatar_url,omitempty"`
	Score        float64 `json:"score"`
	DisplayValue string  `json:"display_value"`
	Trend        string  `json:"trend"` // up, down, same
	Change       int     `json:"change"`
}

// GetLeaderboard returns a formatted leaderboard
func (rm *RankingManager) GetLeaderboard(category string, limit int) (*Leaderboard, error) {
	ranking, err := rm.GetRanking(category)
	if err != nil {
		return nil, err
	}

	if limit > len(ranking.Entries) {
		limit = len(ranking.Entries)
	}

	entries := make([]*LeaderboardEntry, limit)
	for i, entry := range ranking.Entries[:limit] {
		trend := "same"
		if entry.Change > 0 {
			trend = "up"
		} else if entry.Change < 0 {
			trend = "down"
		}

		entries[i] = &LeaderboardEntry{
			Rank:         entry.Rank,
			MinerID:      entry.MinerID,
			MinerName:    entry.MinerName,
			Score:        entry.Score,
			DisplayValue: formatValue(category, entry.Value),
			Trend:        trend,
			Change:       entry.Change,
		}
	}

	titles := map[string]string{
		"reputation":   "Top Reputation",
		"earnings":     "Top Earners",
		"tasks":        "Most Active",
		"success_rate": "Highest Success Rate",
		"uptime":       "Best Uptime",
		"latency":      "Lowest Latency",
	}

	descriptions := map[string]string{
		"reputation":   "Miners with the highest reputation scores",
		"earnings":     "Miners who have earned the most AIT",
		"tasks":        "Miners who have completed the most tasks",
		"success_rate": "Miners with the highest success rates",
		"uptime":       "Miners with the best uptime",
		"latency":      "Miners with the lowest latency",
	}

	return &Leaderboard{
		Category:    category,
		Title:       titles[category],
		Description: descriptions[category],
		UpdatedAt:   ranking.UpdatedAt,
		Entries:     entries,
	}, nil
}

// formatValue formats the value for display
func formatValue(category string, value float64) string {
	switch category {
	case "reputation":
		return fmt.Sprintf("%.1f", value)
	case "earnings":
		return fmt.Sprintf("%.0f AIT", value)
	case "tasks":
		return fmt.Sprintf("%.0f tasks", value)
	case "success_rate":
		return fmt.Sprintf("%.1f%%", value*100)
	case "uptime":
		return fmt.Sprintf("%.1f%%", value*100)
	case "latency":
		return fmt.Sprintf("%.0f ms", value)
	default:
		return fmt.Sprintf("%.2f", value)
	}
}

// StartPeriodicUpdate starts periodic ranking updates
func (rm *RankingManager) StartPeriodicUpdate(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				rm.UpdateRankings()
			}
		}
	}()
}
