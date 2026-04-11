package router

import (
	"context"
	"testing"
	"time"
)

func TestNewRouter(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	if router == nil {
		t.Fatal("NewRouter returned nil")
	}

	nodes := router.GetNodes()
	if len(nodes) != 0 {
		t.Errorf("expected 0 nodes, got %d", len(nodes))
	}
}

func TestRouter_AddAndRemoveNode(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	node := &BaseNode{
		ID:      "node-1",
		Address: "localhost:8080",
		Weight:  1.0,
		Load:    0.5,
		Healthy: true,
	}

	router.AddNode(node)
	nodes := router.GetNodes()
	if len(nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(nodes))
	}

	// Add duplicate
	router.AddNode(node)
	nodes = router.GetNodes()
	if len(nodes) != 1 {
		t.Errorf("expected 1 node after duplicate add, got %d", len(nodes))
	}

	router.RemoveNode("node-1")
	nodes = router.GetNodes()
	if len(nodes) != 0 {
		t.Errorf("expected 0 nodes after remove, got %d", len(nodes))
	}
}

func TestRouter_Route(t *testing.T) {
	config := DefaultConfig()
	config.Strategy = StrategyWeighted
	router := NewRouter(config, nil)

	for i := 1; i <= 3; i++ {
		router.AddNode(&BaseNode{
			ID:      "node-" + string(rune('0'+i)),
			Address: "localhost:808" + string(rune('0'+i)),
			Weight:  1.0,
			Load:    0.5,
			Healthy: true,
		})
	}

	ctx := context.Background()
	node, err := router.Route(ctx, "key-1")
	if err != nil {
		t.Fatalf("Route failed: %v", err)
	}

	if node == nil {
		t.Fatal("Route returned nil node")
	}

	if !node.IsHealthy() {
		t.Error("returned node should be healthy")
	}
}

func TestRouter_RouteNoHealthyNodes(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	router.AddNode(&BaseNode{
		ID:      "node-1",
		Address: "localhost:8080",
		Healthy: false,
	})

	ctx := context.Background()
	_, err := router.Route(ctx, "key-1")
	if err == nil {
		t.Error("expected error when no healthy nodes")
	}
}

func TestRouter_RouteWithRetry(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	router.AddNode(&BaseNode{
		ID:      "node-1",
		Address: "localhost:8080",
		Weight:  1.0,
		Healthy: true,
	})

	ctx := context.Background()
	node, err := router.RouteWithRetry(ctx, "key-1", 3)
	if err != nil {
		t.Fatalf("RouteWithRetry failed: %v", err)
	}
	if node == nil {
		t.Fatal("RouteWithRetry returned nil")
	}
}

func TestRouter_UpdateNode(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	node1 := &BaseNode{ID: "node-1", Address: "localhost:8080", Weight: 1.0, Healthy: true}
	router.AddNode(node1)

	node2 := &BaseNode{ID: "node-1", Address: "localhost:9090", Weight: 2.0, Healthy: true}
	router.UpdateNode(node2)

	nodes := router.GetNodes()
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}

	if nodes[0].GetAddress() != "localhost:9090" {
		t.Errorf("expected updated address localhost:9090, got %s", nodes[0].GetAddress())
	}
}

func TestRouter_GetHealthyNodes(t *testing.T) {
	config := DefaultConfig()
	router := NewRouter(config, nil)

	router.AddNode(&BaseNode{ID: "node-1", Healthy: true})
	router.AddNode(&BaseNode{ID: "node-2", Healthy: false})
	router.AddNode(&BaseNode{ID: "node-3", Healthy: true})

	healthy := router.GetHealthyNodes()
	if len(healthy) != 2 {
		t.Errorf("expected 2 healthy nodes, got %d", len(healthy))
	}
}

func TestHashRing(t *testing.T) {
	ring := NewHashRing(150)

	ring.AddNode("node-1", 1.0)
	ring.AddNode("node-2", 1.0)
	ring.AddNode("node-3", 1.0)

	// GetNode should return a valid node
	node := ring.GetNode("test-key")
	if node == "" {
		t.Error("expected non-empty node ID")
	}

	// Same key should return same node (consistent)
	node2 := ring.GetNode("test-key")
	if node != node2 {
		t.Errorf("consistent hash violated: %s != %s", node, node2)
	}

	// Remove node
	ring.RemoveNode("node-1")
	removed := ring.GetNode("test-key")
	_ = removed // Should not panic
}

func TestScoreCalculator(t *testing.T) {
	calc := NewScoreCalculator(DefaultScoreWeights())

	node := &BaseNode{
		ID:      "node-1",
		Address: "localhost:8080",
		Weight:  1.0,
		Latency: 50 * time.Millisecond,
		Load:    0.3,
		Healthy: true,
	}

	stats := &NodeStats{
		SuccessRate: 0.95,
		Reputation:  80,
		Price:       30,
	}

	score := calc.CalculateScore(node, stats)
	if score < 0 || score > 1 {
		t.Errorf("score should be between 0 and 1, got %f", score)
	}
}

func TestScoreCalculator_SelectBest(t *testing.T) {
	calc := NewScoreCalculator(DefaultScoreWeights())

	nodes := []Node{
		&BaseNode{ID: "node-1", Latency: 50 * time.Millisecond, Load: 0.3, Healthy: true},
		&BaseNode{ID: "node-2", Latency: 20 * time.Millisecond, Load: 0.1, Healthy: true},
	}

	statsMap := map[string]*NodeStats{
		"node-1": {SuccessRate: 0.9, Reputation: 70, Price: 30},
		"node-2": {SuccessRate: 0.95, Reputation: 90, Price: 20},
	}

	best, score := calc.SelectBest(nodes, statsMap)
	if best == nil {
		t.Fatal("SelectBest returned nil")
	}
	if score < 0 || score > 1 {
		t.Errorf("score should be between 0 and 1, got %f", score)
	}
}
