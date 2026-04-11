// Package eventbus provides module initialization
package eventbus

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Module represents eventbus module
type Module struct {
	natsBus *NATSEventBus
}

// NewModule creates a new eventbus module
func NewModule(db *gorm.DB, natsURL string) (*Module, error) {
	// Create NATS event bus
	var natsBus *NATSEventBus
	var err error

	if natsURL != "" {
		natsBus, err = NewNATSEventBus(natsURL)
		if err != nil {
			return nil, err
		}
	}

	return &Module{
		natsBus: natsBus,
	}, nil
}

// RegisterRoutes registers module routes
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	// Event bus typically doesn't expose HTTP routes
	// It's used internally for event publishing/subscribing
}

// GetEventBus returns the NATS event bus
func (m *Module) GetEventBus() *NATSEventBus {
	return m.natsBus
}

// Close closes the event bus
func (m *Module) Close() {
	if m.natsBus != nil {
		m.natsBus.Close()
	}
}
