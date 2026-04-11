// Package models provides ecommerce data models
package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ShipmentStatus represents shipment status
type ShipmentStatus string

const (
	ShipmentStatusPending         ShipmentStatus = "pending"          // 待发货
	ShipmentStatusPickedUp        ShipmentStatus = "picked_up"        // 已揽收
	ShipmentStatusInTransit       ShipmentStatus = "in_transit"       // 运输中
	ShipmentStatusOutForDelivery  ShipmentStatus = "out_for_delivery" // 派送中
	ShipmentStatusDelivered       ShipmentStatus = "delivered"        // 已送达
	ShipmentStatusFailed          ShipmentStatus = "failed"           // 派送失败
	ShipmentStatusReturned        ShipmentStatus = "returned"         // 已退回
)

// Shipment represents a shipment
type Shipment struct {
	ID             string         `json:"id" gorm:"primaryKey;type:uuid"`
	OrderID        string         `json:"order_id" gorm:"uniqueIndex;not null"`
	Carrier        string         `json:"carrier" gorm:"not null"`
	TrackingNumber string         `json:"tracking_number" gorm:"not null"`
	Status         ShipmentStatus `json:"status" gorm:"default:pending;index"`

	// Shipping details
	Weight      float64 `json:"weight"`       // kg
	Dimensions  string  `json:"dimensions"`   // LxWxH cm
	ShippingFee int64   `json:"shipping_fee"`
	Currency    string  `json:"currency" gorm:"default:'AIZC'"`

	// Addresses
	FromAddress string `json:"from_address"`
	ToAddress   string `json:"to_address"`

	// Timestamps
	PickedUpAt        *time.Time `json:"picked_up_at"`
	DeliveredAt       *time.Time `json:"delivered_at"`
	EstimatedDelivery *time.Time `json:"estimated_delivery"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	// Relationships
	TrackingEvents []TrackingEvent `json:"tracking_events,omitempty" gorm:"foreignKey:ShipmentID"`
}

// TableName returns the table name
func (Shipment) TableName() string {
	return "ecommerce_shipments"
}

// NewShipment creates a new shipment
func NewShipment(orderID, carrier, trackingNumber string) (*Shipment, error) {
	if orderID == "" {
		return nil, errors.New("order ID is required")
	}
	if carrier == "" {
		return nil, errors.New("carrier is required")
	}
	if trackingNumber == "" {
		return nil, errors.New("tracking number is required")
	}

	now := time.Now()
	return &Shipment{
		ID:             uuid.New().String(),
		OrderID:        orderID,
		Carrier:        carrier,
		TrackingNumber: trackingNumber,
		Status:         ShipmentStatusPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

// CanTransitionTo checks if status can transition to target
func (s *Shipment) CanTransitionTo(target ShipmentStatus) bool {
	validTransitions := map[ShipmentStatus][]ShipmentStatus{
		ShipmentStatusPending:        {ShipmentStatusPickedUp, ShipmentStatusFailed},
		ShipmentStatusPickedUp:       {ShipmentStatusInTransit, ShipmentStatusFailed},
		ShipmentStatusInTransit:      {ShipmentStatusOutForDelivery, ShipmentStatusFailed, ShipmentStatusReturned},
		ShipmentStatusOutForDelivery: {ShipmentStatusDelivered, ShipmentStatusFailed},
		ShipmentStatusFailed:         {ShipmentStatusInTransit, ShipmentStatusReturned},
	}

	if s.Status == target {
		return true
	}

	validTargets, exists := validTransitions[s.Status]
	if !exists {
		return false
	}

	for _, valid := range validTargets {
		if valid == target {
			return true
		}
	}
	return false
}

// UpdateStatus updates shipment status
func (s *Shipment) UpdateStatus(status ShipmentStatus) error {
	if !s.CanTransitionTo(status) {
		return errors.New("invalid status transition")
	}

	s.Status = status
	s.UpdatedAt = time.Now()

	now := time.Now()
	switch status {
	case ShipmentStatusPickedUp:
		s.PickedUpAt = &now
	case ShipmentStatusDelivered:
		s.DeliveredAt = &now
	}

	return nil
}

// AddTrackingEvent adds a tracking event
func (s *Shipment) AddTrackingEvent(status ShipmentStatus, description, location string, timestamp time.Time) *TrackingEvent {
	event := TrackingEvent{
		ID:          uuid.New().String(),
		ShipmentID:  s.ID,
		Status:      status,
		Description: description,
		Location:    location,
		Timestamp:   timestamp,
		CreatedAt:   time.Now(),
	}
	s.TrackingEvents = append(s.TrackingEvents, event)
	return &event
}

// TrackingEvent represents a tracking event
type TrackingEvent struct {
	ID          string         `json:"id" gorm:"primaryKey;type:uuid"`
	ShipmentID  string         `json:"shipment_id" gorm:"index;not null"`
	Status      ShipmentStatus `json:"status"`
	Description string         `json:"description"`
	Location    string         `json:"location"`
	Timestamp   time.Time      `json:"timestamp"`
	CreatedAt   time.Time      `json:"created_at"`
}

// TableName returns the table name
func (TrackingEvent) TableName() string {
	return "ecommerce_tracking_events"
}

// LogisticsCarrier represents a logistics carrier
type LogisticsCarrier struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid"`
	Name        string    `json:"name" gorm:"not null"`
	Code        string    `json:"code" gorm:"uniqueIndex;not null"`
	APIEndpoint string    `json:"api_endpoint"`
	APIKey      string    `json:"api_key"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name
func (LogisticsCarrier) TableName() string {
	return "ecommerce_logistics_carriers"
}

// ShippingTemplate represents a shipping fee template
type ShippingTemplate struct {
	ID         string    `json:"id" gorm:"primaryKey;type:uuid"`
	MerchantID string    `json:"merchant_id" gorm:"index;not null"`
	Name       string    `json:"name" gorm:"not null"`
	IsDefault  bool      `json:"is_default" gorm:"default:false"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Relationships
	Rules []ShippingRule `json:"rules,omitempty" gorm:"foreignKey:TemplateID"`
}

// TableName returns the table name
func (ShippingTemplate) TableName() string {
	return "ecommerce_shipping_templates"
}

// ShippingRule represents a shipping rule
type ShippingRule struct {
	ID               string    `json:"id" gorm:"primaryKey;type:uuid"`
	TemplateID       string    `json:"template_id" gorm:"index;not null"`
	Region           string    `json:"region" gorm:"not null"`
	FirstWeight      int       `json:"first_weight"`      // g
	FirstFee         int64     `json:"first_fee"`
	ContinueWeight   int       `json:"continue_weight"`   // g
	ContinueFee      int64     `json:"continue_fee"`
	FreeShippingAmount int64   `json:"free_shipping_amount"` // Free shipping if order >= this amount
	CreatedAt        time.Time `json:"created_at"`
}

// TableName returns the table name
func (ShippingRule) TableName() string {
	return "ecommerce_shipping_rules"
}
