// Package models provides marketplace data models
package models

import (
	"time"

	"github.com/google/uuid"
)

// ReviewStatus represents the status of a review
type ReviewStatus string

const (
	// ReviewStatusPending - review is pending moderation
	ReviewStatusPending ReviewStatus = "pending"
	// ReviewStatusApproved - review is approved
	ReviewStatusApproved ReviewStatus = "approved"
	// ReviewStatusRejected - review is rejected
	ReviewStatusRejected ReviewStatus = "rejected"
	// ReviewStatusFlagged - review is flagged for review
	ReviewStatusFlagged ReviewStatus = "flagged"
)

// Review represents a resource review
// Users can only submit reviews after purchasing the resource
type Review struct {
	ID         string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID     string     `json:"user_id" gorm:"index:idx_review_user_resource,unique;not null"`
	ResourceID string     `json:"resource_id" gorm:"index:idx_review_user_resource,unique;not null"`
	TxID       string     `json:"tx_id" gorm:"index;not null"` // Associated transaction ID

	// Review content
	Rating     int        `json:"rating" gorm:"not null;check:rating >= 1 AND rating <= 5"` // 1-5 stars
	Title      string     `json:"title" gorm:"size:200"`
	Comment    string     `json:"comment" gorm:"type:text"`
	Pros       []string   `json:"pros" gorm:"serializer:json"`
	Cons       []string   `json:"cons" gorm:"serializer:json"`

	// Helpfulness
	Helpful    int        `json:"helpful" gorm:"default:0"`   // Number of helpful votes
	NotHelpful int        `json:"not_helpful" gorm:"default:0"` // Number of not helpful votes

	// Status
	Status     ReviewStatus `json:"status" gorm:"default:approved"`
	FlaggedReason string    `json:"flagged_reason"`

	// Version this review is for
	Version    string     `json:"version"` // Version of the resource at time of review

	// Response from seller
	SellerResponse   string     `json:"seller_response"`
	SellerResponseAt *time.Time `json:"seller_response_at"`

	// Timestamps
	CreatedAt  time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for the review
func (Review) TableName() string {
	return "marketplace_reviews"
}

// NewReview creates a new review
func NewReview(userID, resourceID, txID string, rating int, comment string) *Review {
	return &Review{
		ID:         uuid.New().String(),
		UserID:     userID,
		ResourceID: resourceID,
		TxID:       txID,
		Rating:     rating,
		Comment:    comment,
		Pros:       make([]string, 0),
		Cons:       make([]string, 0),
		Status:     ReviewStatusPending,
		Helpful:    0,
		NotHelpful: 0,
	}
}

// IsValidRating checks if the rating is valid
func (r *Review) IsValidRating() bool {
	return r.Rating >= 1 && r.Rating <= 5
}

// AddHelpfulVote adds a helpful vote
func (r *Review) AddHelpfulVote() {
	r.Helpful++
}

// AddNotHelpfulVote adds a not helpful vote
func (r *Review) AddNotHelpfulVote() {
	r.NotHelpful++
}

// GetHelpfulnessScore returns the helpfulness score
func (r *Review) GetHelpfulnessScore() int {
	return r.Helpful - r.NotHelpful
}

// CanRespond checks if the seller can respond to this review
func (r *Review) CanRespond(sellerID string, resourceOwnerID string) bool {
	return sellerID == resourceOwnerID && r.SellerResponse == ""
}

// AddSellerResponse adds a seller response
func (r *Review) AddSellerResponse(response string) {
	r.SellerResponse = response
	now := time.Now()
	r.SellerResponseAt = &now
}

// ReviewVote represents a user's vote on a review
type ReviewVote struct {
	ID       string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID   string    `json:"user_id" gorm:"index:idx_vote_user_review,unique;not null"`
	ReviewID string    `json:"review_id" gorm:"index:idx_vote_user_review,unique;not null"`
	IsHelpful bool     `json:"is_helpful"` // true = helpful, false = not helpful
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// TableName returns the table name for the review vote
func (ReviewVote) TableName() string {
	return "marketplace_review_votes"
}

// ReviewSummary represents aggregated review statistics for a resource
type ReviewSummary struct {
	ResourceID     string  `json:"resource_id"`
	AverageRating  float64 `json:"average_rating"`
	TotalReviews   int     `json:"total_reviews"`
	FiveStarCount  int     `json:"five_star_count"`
	FourStarCount  int     `json:"four_star_count"`
	ThreeStarCount int     `json:"three_star_count"`
	TwoStarCount   int     `json:"two_star_count"`
	OneStarCount   int     `json:"one_star_count"`
}

// Distribution returns the rating distribution as percentages
func (s *ReviewSummary) Distribution() map[int]float64 {
	total := float64(s.TotalReviews)
	if total == 0 {
		return map[int]float64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	}
	return map[int]float64{
		5: float64(s.FiveStarCount) / total * 100,
		4: float64(s.FourStarCount) / total * 100,
		3: float64(s.ThreeStarCount) / total * 100,
		2: float64(s.TwoStarCount) / total * 100,
		1: float64(s.OneStarCount) / total * 100,
	}
}
