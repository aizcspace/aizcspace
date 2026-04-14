// Package service provides miner pool management
package service

import (
	"fmt"
	"math/rand"
	"sync"

	"gaas-platform/backend/internal/miner/aiapi/types"
)

// MinerPool manages miner nodes
type MinerPool struct {
	miners map[string]*types.MinerNode
	mu     sync.RWMutex
}

// NewMinerPool creates a new miner pool
func NewMinerPool() *MinerPool {
	return &MinerPool{
		miners: make(map[string]*types.MinerNode),
	}
}

// AddMockMiners adds mock miners for testing/development
func (p *MinerPool) AddMockMiners() {
	p.addMockMiners()
}

// Register registers a miner node
func (p *MinerPool) Register(miner *types.MinerNode) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.miners[miner.ID] = miner
}

// Unregister unregisters a miner node
func (p *MinerPool) Unregister(minerID string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.miners, minerID)
}

// Get gets a miner by ID
func (p *MinerPool) Get(minerID string) *types.MinerNode {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.miners[minerID]
}

// SelectOptimal selects the optimal miner for a model
func (p *MinerPool) SelectOptimal(model string) *types.MinerNode {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Filter miners that support the model
	var candidates []*types.MinerNode
	for _, miner := range p.miners {
		if miner.Status == "online" && p.supportsModel(miner, model) {
			candidates = append(candidates, miner)
		}
	}

	if len(candidates) == 0 {
		// Return a random miner for testing
		for _, miner := range p.miners {
			return miner
		}
		return nil
	}

	// Select based on load and latency
	var best *types.MinerNode
	bestScore := -1.0

	for _, miner := range candidates {
		score := p.calculateScore(miner)
		if score > bestScore {
			bestScore = score
			best = miner
		}
	}

	return best
}

// List lists all miners
func (p *MinerPool) List() []*types.MinerNode {
	p.mu.RLock()
	defer p.mu.RUnlock()

	miners := make([]*types.MinerNode, 0, len(p.miners))
	for _, miner := range p.miners {
		miners = append(miners, miner)
	}

	return miners
}

// supportsModel checks if a miner supports a model
func (p *MinerPool) supportsModel(miner *types.MinerNode, model string) bool {
	for _, m := range miner.Models {
		if m == model {
			return true
		}
	}
	return false
}

// calculateScore calculates a score for miner selection
func (p *MinerPool) calculateScore(miner *types.MinerNode) float64 {
	// Lower latency and load = higher score
	latencyScore := 1.0 / (1.0 + float64(miner.Latency)/1000.0)
	loadScore := 1.0 - miner.Load
	reputationScore := miner.Reputation / 100.0

	// Weighted sum
	return latencyScore*0.4 + loadScore*0.3 + reputationScore*0.3
}

// addMockMiners adds mock miners for testing
func (p *MinerPool) addMockMiners() {
	models := []string{
		"claude-3-opus", "claude-3-sonnet",
		"gemini-pro", "kimi-k2",
		"gpt-4", "gpt-3.5-turbo",
	}

	for i := 1; i <= 5; i++ {
		miner := &types.MinerNode{
			ID:         fmt.Sprintf("miner-%d", i),
			Endpoint:   fmt.Sprintf("http://miner-%d.local:8080", i),
			Models:     models,
			Status:     "online",
			Latency:    int64(rand.Intn(100) + 50),
			Load:       rand.Float64() * 0.5,
			Reputation: rand.Float64()*20 + 80,
		}
		p.miners[miner.ID] = miner
	}
}
