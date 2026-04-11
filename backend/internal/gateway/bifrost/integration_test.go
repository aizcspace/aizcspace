//go:build integration

package bifrost

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_Health checks Bifrost health endpoint
func TestIntegration_Health(t *testing.T) {
	client := DefaultClient()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.Health(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ok", resp.Status)
}

// TestIntegration_ListModels retrieves models from Bifrost
func TestIntegration_ListModels(t *testing.T) {
	client := DefaultClient()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.ListModels(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Data)
	assert.Equal(t, "list", resp.Object)

	// Print first few models for verification
	t.Logf("Found %d models", len(resp.Data))
	for i, model := range resp.Data {
		if i >= 5 {
			break
		}
		t.Logf("  - %s (owned by: %s)", model.ID, model.OwnedBy)
	}
}
