package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewShipment(t *testing.T) {
	shipment, err := NewShipment("order-123", "SF Express", "SF1234567890")
	assert.NoError(t, err)
	assert.NotEmpty(t, shipment.ID)
	assert.Equal(t, "order-123", shipment.OrderID)
	assert.Equal(t, "SF Express", shipment.Carrier)
	assert.Equal(t, "SF1234567890", shipment.TrackingNumber)
	assert.Equal(t, ShipmentStatusPending, shipment.Status)
}

func TestShipmentStatusTransition(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")

	// Pending -> PickedUp
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusPickedUp))
	shipment.Status = ShipmentStatusPickedUp

	// PickedUp -> InTransit
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusInTransit))
	shipment.Status = ShipmentStatusInTransit

	// InTransit -> OutForDelivery
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusOutForDelivery))
	shipment.Status = ShipmentStatusOutForDelivery

	// OutForDelivery -> Delivered
	assert.True(t, shipment.CanTransitionTo(ShipmentStatusDelivered))
}

func TestShipmentUpdateStatus(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")

	err := shipment.UpdateStatus(ShipmentStatusPickedUp)
	assert.NoError(t, err)
	assert.Equal(t, ShipmentStatusPickedUp, shipment.Status)
	assert.NotNil(t, shipment.PickedUpAt)

	// Invalid transition
	err = shipment.UpdateStatus(ShipmentStatusPending)
	assert.Error(t, err)
}

func TestAddTrackingEvent(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")

	event := shipment.AddTrackingEvent(ShipmentStatusInTransit, "Package in transit", "Beijing", time.Now())
	assert.NotEmpty(t, event.ID)
	assert.Equal(t, ShipmentStatusInTransit, event.Status)
	assert.Equal(t, "Package in transit", event.Description)
	assert.Equal(t, "Beijing", event.Location)
	assert.Len(t, shipment.TrackingEvents, 1)
}

func TestNewShipmentWithEmptyOrderID(t *testing.T) {
	_, err := NewShipment("", "SF", "TRACK123")
	assert.Error(t, err)
}

func TestNewShipmentWithEmptyCarrier(t *testing.T) {
	_, err := NewShipment("order-123", "", "TRACK123")
	assert.Error(t, err)
}

func TestNewShipmentWithEmptyTrackingNumber(t *testing.T) {
	_, err := NewShipment("order-123", "SF", "")
	assert.Error(t, err)
}

func TestShipmentCanTransitionToInvalid(t *testing.T) {
	shipment, _ := NewShipment("order-123", "SF", "TRACK123")
	shipment.Status = ShipmentStatusDelivered

	// Cannot go back to pending
	assert.False(t, shipment.CanTransitionTo(ShipmentStatusPending))
}
