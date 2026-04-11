package trigger

import (
	"log"
	"time"
)

// TriggerConfig holds trigger configuration
type TriggerConfig struct {
	NewProductNotifyLimit  int
	NewProductMinQuality  float64
	HotProductThreshold   float64
	HotProductBoostWeight float64
	LowStockThreshold     int
	LowStockNotifySeller  bool
}

// DefaultTriggerConfig returns default trigger config
func DefaultTriggerConfig() *TriggerConfig {
	return &TriggerConfig{
		NewProductNotifyLimit:  100,
		NewProductMinQuality:   0.6,
		HotProductThreshold:    2.0,
		HotProductBoostWeight:  1.5,
		LowStockThreshold:     10,
		LowStockNotifySeller:   true,
	}
}

// WeightBoostHot is the weight multiplier for hot products
const WeightBoostHot = 1.5

// GetDefaultTriggerConfig is exported alias
func GetDefaultTriggerConfig() *TriggerConfig {
	return DefaultTriggerConfig()
}

// LogTrigger logs a trigger event
func LogTrigger(triggerType, productID string, userCount int) {
	log.Printf("[Trigger] Type: %s, Product: %s, Users: %d, Time: %s",
		triggerType, productID, userCount, time.Now().Format(time.RFC3339))
}
