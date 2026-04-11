// Package router 提供智能路由和负载均衡策略
// 用于矿工路由、API网关、服务发现等场景
package router

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"
)

// Node 路由节点接口
type Node interface {
	GetID() string
	GetAddress() string
	GetWeight() float64
	GetLatency() time.Duration
	GetLoad() float64 // 0.0 - 1.0
	IsHealthy() bool
}

// BaseNode 基础节点实现
type BaseNode struct {
	ID      string
	Address string
	Weight  float64
	Latency time.Duration
	Load    float64
	Healthy bool
}

func (n *BaseNode) GetID() string           { return n.ID }
func (n *BaseNode) GetAddress() string      { return n.Address }
func (n *BaseNode) GetWeight() float64      { return n.Weight }
func (n *BaseNode) GetLatency() time.Duration { return n.Latency }
func (n *BaseNode) GetLoad() float64        { return n.Load }
func (n *BaseNode) IsHealthy() bool         { return n.Healthy }

// Strategy 路由策略类型
type Strategy string

const (
	// StrategyRoundRobin 轮询
	StrategyRoundRobin Strategy = "round_robin"
	// StrategyWeighted 加权
	StrategyWeighted Strategy = "weighted"
	// StrategyLeastLatency 最低延迟
	StrategyLeastLatency Strategy = "least_latency"
	// StrategyLeastLoad 最低负载
	StrategyLeastLoad Strategy = "least_load"
	// StrategyRandom 随机
	StrategyRandom Strategy = "random"
	// StrategyConsistentHash 一致性哈希
	StrategyConsistentHash Strategy = "consistent_hash"
)

// Router 路由器
type Router struct {
	strategy    Strategy
	nodes       []Node
	healthCheck HealthChecker
	mu          sync.RWMutex
	rrIndex     int // 轮询索引
	hashRing    *HashRing
}

// RouterConfig 路由器配置
type RouterConfig struct {
	Strategy          Strategy
	HealthCheckInterval time.Duration
	EnableAutoRetry   bool
	MaxRetries        int
}

// DefaultConfig 返回默认配置
func DefaultConfig() RouterConfig {
	return RouterConfig{
		Strategy:            StrategyWeighted,
		HealthCheckInterval: 30 * time.Second,
		EnableAutoRetry:     true,
		MaxRetries:          3,
	}
}

// HealthChecker 健康检查接口
type HealthChecker interface {
	Check(ctx context.Context, node Node) (bool, error)
}

// defaultHealthChecker 默认健康检查器
type defaultHealthChecker struct{}

func (d *defaultHealthChecker) Check(ctx context.Context, node Node) (bool, error) {
	return node.IsHealthy(), nil
}

// NewRouter 创建新的路由器
func NewRouter(config RouterConfig, healthCheck HealthChecker) *Router {
	if healthCheck == nil {
		healthCheck = &defaultHealthChecker{}
	}
	r := &Router{
		strategy:    config.Strategy,
		healthCheck: healthCheck,
		nodes:       make([]Node, 0),
		rrIndex:     0,
	}

	if config.Strategy == StrategyConsistentHash {
		r.hashRing = NewHashRing(150) // 150 虚拟节点
	}

	return r
}

// AddNode 添加节点
func (r *Router) AddNode(node Node) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 检查是否已存在
	for _, n := range r.nodes {
		if n.GetID() == node.GetID() {
			return
		}
	}

	r.nodes = append(r.nodes, node)

	if r.hashRing != nil {
		r.hashRing.AddNode(node.GetID(), node.GetWeight())
	}
}

// RemoveNode 移除节点
func (r *Router) RemoveNode(nodeID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, n := range r.nodes {
		if n.GetID() == nodeID {
			r.nodes = append(r.nodes[:i], r.nodes[i+1:]...)
			break
		}
	}

	if r.hashRing != nil {
		r.hashRing.RemoveNode(nodeID)
	}
}

// UpdateNode 更新节点
func (r *Router) UpdateNode(node Node) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, n := range r.nodes {
		if n.GetID() == node.GetID() {
			r.nodes[i] = node
			return
		}
	}
}

// Route 路由到目标节点
func (r *Router) Route(ctx context.Context, key string) (Node, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	healthyNodes := r.getHealthyNodes()
	if len(healthyNodes) == 0 {
		return nil, errors.New("no healthy nodes available")
	}

	switch r.strategy {
	case StrategyRoundRobin:
		return r.roundRobin(healthyNodes)
	case StrategyWeighted:
		return r.weighted(healthyNodes)
	case StrategyLeastLatency:
		return r.leastLatency(healthyNodes)
	case StrategyLeastLoad:
		return r.leastLoad(healthyNodes)
	case StrategyRandom:
		return r.random(healthyNodes)
	case StrategyConsistentHash:
		return r.consistentHash(healthyNodes, key)
	default:
		return r.weighted(healthyNodes)
	}
}

// RouteWithRetry 带重试的路由
func (r *Router) RouteWithRetry(ctx context.Context, key string, maxRetries int) (Node, error) {
	var lastErr error
	for i := 0; i <= maxRetries; i++ {
		node, err := r.Route(ctx, key)
		if err == nil {
			return node, nil
		}
		lastErr = err
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	return nil, lastErr
}

// GetNodes 获取所有节点
func (r *Router) GetNodes() []Node {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Node, len(r.nodes))
	copy(result, r.nodes)
	return result
}

// GetHealthyNodes 获取健康节点
func (r *Router) GetHealthyNodes() []Node {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.getHealthyNodes()
}

// 内部方法: 获取健康节点
func (r *Router) getHealthyNodes() []Node {
	var healthy []Node
	for _, n := range r.nodes {
		if n.IsHealthy() {
			healthy = append(healthy, n)
		}
	}
	return healthy
}

// 轮询策略
func (r *Router) roundRobin(nodes []Node) (Node, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes available")
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	node := nodes[r.rrIndex%len(nodes)]
	r.rrIndex++
	return node, nil
}

// 加权策略
func (r *Router) weighted(nodes []Node) (Node, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes available")
	}
	if len(nodes) == 1 {
		return nodes[0], nil
	}

	totalWeight := 0.0
	for _, n := range nodes {
		totalWeight += n.GetWeight()
	}

	randomWeight := rand.Float64() * totalWeight
	currentWeight := 0.0

	for _, n := range nodes {
		currentWeight += n.GetWeight()
		if randomWeight <= currentWeight {
			return n, nil
		}
	}

	return nodes[len(nodes)-1], nil
}

// 最低延迟策略
func (r *Router) leastLatency(nodes []Node) (Node, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes available")
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].GetLatency() < nodes[j].GetLatency()
	})

	return nodes[0], nil
}

// 最低负载策略
func (r *Router) leastLoad(nodes []Node) (Node, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes available")
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].GetLoad() < nodes[j].GetLoad()
	})

	return nodes[0], nil
}

// 随机策略
func (r *Router) random(nodes []Node) (Node, error) {
	if len(nodes) == 0 {
		return nil, errors.New("no nodes available")
	}
	return nodes[rand.Intn(len(nodes))], nil
}

// 一致性哈希策略
func (r *Router) consistentHash(nodes []Node, key string) (Node, error) {
	if r.hashRing == nil || key == "" {
		return r.weighted(nodes)
	}

	nodeID := r.hashRing.GetNode(key)
	for _, n := range nodes {
		if n.GetID() == nodeID {
			return n, nil
		}
	}

	return r.weighted(nodes)
}

// HashRing 一致性哈希环
type HashRing struct {
	replicas int
	nodes    map[string]bool
	ring     map[uint32]string
	sorted   []uint32
}

// NewHashRing 创建新的哈希环
func NewHashRing(replicas int) *HashRing {
	if replicas <= 0 {
		replicas = 150
	}
	return &HashRing{
		replicas: replicas,
		nodes:    make(map[string]bool),
		ring:     make(map[uint32]string),
	}
}

// AddNode 添加节点
func (h *HashRing) AddNode(nodeID string, weight float64) {
	if _, ok := h.nodes[nodeID]; ok {
		return
	}

	h.nodes[nodeID] = true
	replicas := int(float64(h.replicas) * weight)
	if replicas < 1 {
		replicas = 1
	}

	for i := 0; i < replicas; i++ {
		key := hash(nodeID + "-" + string(rune(i)))
		h.ring[key] = nodeID
		h.sorted = append(h.sorted, key)
	}

	sort.Slice(h.sorted, func(i, j int) bool {
		return h.sorted[i] < h.sorted[j]
	})
}

// RemoveNode 移除节点
func (h *HashRing) RemoveNode(nodeID string) {
	if _, ok := h.nodes[nodeID]; !ok {
		return
	}

	delete(h.nodes, nodeID)

	var newSorted []uint32
	for key, id := range h.ring {
		if id == nodeID {
			delete(h.ring, key)
		} else {
			newSorted = append(newSorted, key)
		}
	}

	sort.Slice(newSorted, func(i, j int) bool {
		return newSorted[i] < newSorted[j]
	})
	h.sorted = newSorted
}

// GetNode 获取节点
func (h *HashRing) GetNode(key string) string {
	if len(h.ring) == 0 {
		return ""
	}

	hashKey := hash(key)
	idx := sort.Search(len(h.sorted), func(i int) bool {
		return h.sorted[i] >= hashKey
	})

	if idx == len(h.sorted) {
		idx = 0
	}

	return h.ring[h.sorted[idx]]
}

// hash 计算哈希值
func hash(key string) uint32 {
	var hash uint32
	for i := 0; i < len(key); i++ {
		hash = hash<<5 + hash + uint32(key[i])
	}
	return hash
}

// ScoreCalculator 综合评分计算器
type ScoreCalculator struct {
	weights ScoreWeights
}

// ScoreWeights 评分权重
type ScoreWeights struct {
	LatencyWeight   float64
	LoadWeight      float64
	SuccessWeight   float64
	ReputationWeight float64
	PriceWeight     float64
}

// DefaultScoreWeights 默认评分权重
func DefaultScoreWeights() ScoreWeights {
	return ScoreWeights{
		LatencyWeight:    0.2,
		LoadWeight:       0.2,
		SuccessWeight:    0.2,
		ReputationWeight: 0.2,
		PriceWeight:      0.2,
	}
}

// ScoredNode 带评分的节点
type ScoredNode struct {
	Node  Node
	Score float64
}

// NewScoreCalculator 创建新的评分计算器
func NewScoreCalculator(weights ScoreWeights) *ScoreCalculator {
	return &ScoreCalculator{weights: weights}
}

// CalculateScore 计算节点综合评分
func (c *ScoreCalculator) CalculateScore(node Node, stats *NodeStats) float64 {
	latencyScore := 1.0 - math.Min(float64(node.GetLatency())/1000.0, 1.0)
	loadScore := 1.0 - node.GetLoad()
	successScore := stats.SuccessRate
	reputationScore := stats.Reputation / 100.0
	priceScore := 1.0 - math.Min(stats.Price/100.0, 1.0)

	return latencyScore*c.weights.LatencyWeight +
		loadScore*c.weights.LoadWeight +
		successScore*c.weights.SuccessWeight +
		reputationScore*c.weights.ReputationWeight +
		priceScore*c.weights.PriceWeight
}

// SelectBest 选择最优节点
func (c *ScoreCalculator) SelectBest(nodes []Node, statsMap map[string]*NodeStats) (Node, float64) {
	if len(nodes) == 0 {
		return nil, 0
	}

	var bestNode Node
	var bestScore float64

	for _, node := range nodes {
		stats, ok := statsMap[node.GetID()]
		if !ok {
			stats = &NodeStats{SuccessRate: 1.0, Reputation: 50, Price: 50}
		}

		score := c.CalculateScore(node, stats)
		if score > bestScore {
			bestScore = score
			bestNode = node
		}
	}

	return bestNode, bestScore
}

// NodeStats 节点统计信息
type NodeStats struct {
	SuccessRate float64 // 0.0 - 1.0
	Reputation  float64 // 0.0 - 100.0
	Price       float64 // 相对价格
}
