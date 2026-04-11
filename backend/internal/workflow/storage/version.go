// Package storage provides version management for workflows
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// VersionManager manages workflow versions
type VersionManager struct {
	db *gorm.DB
}

// NewVersionManager creates a new version manager
func NewVersionManager(db *gorm.DB) *VersionManager {
	return &VersionManager{db: db}
}

// VersionDiff represents the difference between two versions
type VersionDiff struct {
	AddedNodes   []map[string]interface{} `json:"added_nodes,omitempty"`
	RemovedNodes []map[string]interface{} `json:"removed_nodes,omitempty"`
	ModifiedNodes []NodeChange           `json:"modified_nodes,omitempty"`
	AddedEdges   []map[string]interface{} `json:"added_edges,omitempty"`
	RemovedEdges []map[string]interface{} `json:"removed_edges,omitempty"`
}

// NodeChange represents a change to a node
type NodeChange struct {
	NodeID      string                 `json:"node_id"`
	OldConfig   map[string]interface{} `json:"old_config,omitempty"`
	NewConfig   map[string]interface{} `json:"new_config,omitempty"`
	Changes     []string               `json:"changes,omitempty"`
}

// CreateVersion creates a new version of a workflow
func (vm *VersionManager) CreateVersion(ctx context.Context, workflowID string, nodes []map[string]interface{}, edges []map[string]interface{}, variables map[string]interface{}, createdBy string, changeLog string) (*WorkflowVersion, error) {
	// Get the current workflow to determine next version number
	var currentVersion int
	result := vm.db.WithContext(ctx).Model(&WorkflowVersion{}).
		Select("COALESCE(MAX(version), 0)").
		Where("workflow_id = ?", workflowID).
		Scan(&currentVersion)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to get current version: %w", result.Error)
	}

	// Create new version
	version := &WorkflowVersion{
		WorkflowID: workflowID,
		Version:    currentVersion + 1,
		Nodes:      nodes,
		Edges:      edges,
		Variables:  variables,
		ChangeLog:  changeLog,
		CreatedBy:  createdBy,
		CreatedAt:  time.Now(),
	}

	if err := vm.db.WithContext(ctx).Create(version).Error; err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	// Update workflow version
	if err := vm.db.WithContext(ctx).Model(&Workflow{}).
		Where("id = ?", workflowID).
		Update("version", version.Version).Error; err != nil {
		return nil, fmt.Errorf("failed to update workflow version: %w", err)
	}

	return version, nil
}

// GetVersion retrieves a specific version
func (vm *VersionManager) GetVersion(ctx context.Context, workflowID string, version int) (*WorkflowVersion, error) {
	var v WorkflowVersion
	if err := vm.db.WithContext(ctx).
		Where("workflow_id = ? AND version = ?", workflowID, version).
		First(&v).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return &v, nil
}

// GetLatestVersion retrieves the latest version
func (vm *VersionManager) GetLatestVersion(ctx context.Context, workflowID string) (*WorkflowVersion, error) {
	var v WorkflowVersion
	if err := vm.db.WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Order("version DESC").
		First(&v).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrWorkflowVersionNotFound
		}
		return nil, err
	}
	return &v, nil
}

// ListVersions lists all versions of a workflow
func (vm *VersionManager) ListVersions(ctx context.Context, workflowID string) ([]*WorkflowVersion, error) {
	var versions []*WorkflowVersion
	if err := vm.db.WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Order("version DESC").
		Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

// CompareVersions compares two versions and returns the differences
func (vm *VersionManager) CompareVersions(ctx context.Context, workflowID string, version1, version2 int) (*VersionDiff, error) {
	v1, err := vm.GetVersion(ctx, workflowID, version1)
	if err != nil {
		return nil, fmt.Errorf("failed to get version %d: %w", version1, err)
	}

	v2, err := vm.GetVersion(ctx, workflowID, version2)
	if err != nil {
		return nil, fmt.Errorf("failed to get version %d: %w", version2, err)
	}

	diff := &VersionDiff{}

	// Compare nodes
	diff.compareNodes(v1.Nodes, v2.Nodes)

	// Compare edges
	diff.compareEdges(v1.Edges, v2.Edges)

	return diff, nil
}

// compareNodes compares nodes between two versions
func (d *VersionDiff) compareNodes(nodes1, nodes2 []map[string]interface{}) {
	// Build maps for easy lookup
	map1 := buildNodeMap(nodes1)
	map2 := buildNodeMap(nodes2)

	// Find added and modified nodes
	for id, node2 := range map2 {
		node1, exists := map1[id]
		if !exists {
			d.AddedNodes = append(d.AddedNodes, node2)
		} else if !nodesEqual(node1, node2) {
			change := NodeChange{
				NodeID:    id,
				OldConfig: node1,
				NewConfig: node2,
				Changes:   findNodeChanges(node1, node2),
			}
			d.ModifiedNodes = append(d.ModifiedNodes, change)
		}
	}

	// Find removed nodes
	for id, node1 := range map1 {
		if _, exists := map2[id]; !exists {
			d.RemovedNodes = append(d.RemovedNodes, node1)
		}
	}
}

// compareEdges compares edges between two versions
func (d *VersionDiff) compareEdges(edges1, edges2 []map[string]interface{}) {
	// Build maps for easy lookup
	map1 := buildEdgeMap(edges1)
	map2 := buildEdgeMap(edges2)

	// Find added edges
	for id, edge2 := range map2 {
		if _, exists := map1[id]; !exists {
			d.AddedEdges = append(d.AddedEdges, edge2)
		}
	}

	// Find removed edges
	for id, edge1 := range map1 {
		if _, exists := map2[id]; !exists {
			d.RemovedEdges = append(d.RemovedEdges, edge1)
		}
	}
}

// buildNodeMap builds a map of nodes by ID
func buildNodeMap(nodes []map[string]interface{}) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})
	for _, node := range nodes {
		if id, ok := node["id"].(string); ok {
			result[id] = node
		}
	}
	return result
}

// buildEdgeMap builds a map of edges by ID
func buildEdgeMap(edges []map[string]interface{}) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})
	for _, edge := range edges {
		if id, ok := edge["id"].(string); ok {
			result[id] = edge
		}
	}
	return result
}

// nodesEqual checks if two nodes are equal
func nodesEqual(n1, n2 map[string]interface{}) bool {
	data1, _ := json.Marshal(n1)
	data2, _ := json.Marshal(n2)
	return string(data1) == string(data2)
}

// findNodeChanges finds the specific changes between two nodes
func findNodeChanges(oldNode, newNode map[string]interface{}) []string {
	var changes []string

	for key, newVal := range newNode {
		if oldVal, exists := oldNode[key]; !exists {
			changes = append(changes, fmt.Sprintf("added %s", key))
		} else if !valuesEqual(oldVal, newVal) {
			changes = append(changes, fmt.Sprintf("changed %s", key))
		}
	}

	for key := range oldNode {
		if _, exists := newNode[key]; !exists {
			changes = append(changes, fmt.Sprintf("removed %s", key))
		}
	}

	return changes
}

// valuesEqual checks if two values are equal
func valuesEqual(v1, v2 interface{}) bool {
	data1, _ := json.Marshal(v1)
	data2, _ := json.Marshal(v2)
	return string(data1) == string(data2)
}

// RollbackToVersion rolls back a workflow to a specific version
func (vm *VersionManager) RollbackToVersion(ctx context.Context, workflowID string, version int) error {
	// Get the version to rollback to
	v, err := vm.GetVersion(ctx, workflowID, version)
	if err != nil {
		return err
	}

	// Update workflow with version data
	updates := map[string]interface{}{
		"nodes":      v.Nodes,
		"edges":      v.Edges,
		"variables":  v.Variables,
		"version":    version,
		"updated_at": time.Now(),
	}

	if err := vm.db.WithContext(ctx).Model(&Workflow{}).
		Where("id = ?", workflowID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to rollback workflow: %w", err)
	}

	return nil
}

// GetVersionHistory returns the version history metadata
func (vm *VersionManager) GetVersionHistory(ctx context.Context, workflowID string, limit int) ([]VersionHistoryItem, error) {
	if limit <= 0 {
		limit = 10
	}

	var versions []WorkflowVersion
	if err := vm.db.WithContext(ctx).
		Select("id, version, change_log, created_by, created_at").
		Where("workflow_id = ?", workflowID).
		Order("version DESC").
		Limit(limit).
		Find(&versions).Error; err != nil {
		return nil, err
	}

	result := make([]VersionHistoryItem, len(versions))
	for i, v := range versions {
		result[i] = VersionHistoryItem{
			Version:   v.Version,
			ChangeLog: v.ChangeLog,
			CreatedBy: v.CreatedBy,
			CreatedAt: v.CreatedAt,
		}
	}

	return result, nil
}

// VersionHistoryItem represents a single version in history
type VersionHistoryItem struct {
	Version   int       `json:"version"`
	ChangeLog string    `json:"change_log"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}
