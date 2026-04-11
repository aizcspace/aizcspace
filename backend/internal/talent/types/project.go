// Package types provides type definitions for the talent module
package types

import (
	"time"
)

// ProjectStatus represents the status of a project
type ProjectStatus string

const (
	ProjectStatusDraft     ProjectStatus = "draft"
	ProjectStatusOpen      ProjectStatus = "open"
	ProjectStatusInReview  ProjectStatus = "in_review"
	ProjectStatusActive    ProjectStatus = "active"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusCancelled ProjectStatus = "cancelled"
)

// ProjectType represents the type of a project
type ProjectType string

const (
	ProjectTypeFixed    ProjectType = "fixed"    // Fixed price
	ProjectTypeHourly   ProjectType = "hourly"   // Hourly rate
	ProjectTypeMilestone ProjectType = "milestone" // Milestone based
)

// Project represents a job/project posting
type Project struct {
	ID          string `json:"id" gorm:"primaryKey"`
	EmployerID  string `json:"employer_id" gorm:"index;not null"`
	Title       string `json:"title"`
	Description string `json:"description"`

	// Requirements
	RequiredSkills []string `json:"required_skills" gorm:"type:text[]"`
	ExperienceLevel string  `json:"experience_level"` // entry, intermediate, expert
	Duration        int     `json:"duration"`         // estimated duration in days

	// Budget
	Type        ProjectType `json:"type"`
	BudgetMin   int64       `json:"budget_min"`
	BudgetMax   int64       `json:"budget_max"`
	HourlyRate  int64       `json:"hourly_rate"`  // for hourly projects

	// Details
	Category    string   `json:"category"`
	Tags        []string `json:"tags" gorm:"type:text[]"`
	Remote      bool     `json:"remote"`
	Location    string   `json:"location"`

	// Status
	Status      ProjectStatus `json:"status"`
	PublishedAt *time.Time    `json:"published_at,omitempty"`
	Deadline    *time.Time    `json:"deadline,omitempty"`

	// Applications
	Applications []Application `json:"applications,omitempty" gorm:"foreignKey:ProjectID"`
	ApplicationCount int       `json:"application_count"`

	// Matching
	RecommendedTalents []string `json:"recommended_talents" gorm:"type:text[]"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Project
func (Project) TableName() string {
	return "projects"
}

// IsOpen checks if the project is open for applications
func (p *Project) IsOpen() bool {
	return p.Status == ProjectStatusOpen
}

// ApplicationStatus represents the status of an application
type ApplicationStatus string

const (
	ApplicationStatusPending    ApplicationStatus = "pending"
	ApplicationStatusReviewing  ApplicationStatus = "reviewing"
	ApplicationStatusShortlisted ApplicationStatus = "shortlisted"
	ApplicationStatusAccepted   ApplicationStatus = "accepted"
	ApplicationStatusRejected   ApplicationStatus = "rejected"
	ApplicationStatusWithdrawn  ApplicationStatus = "withdrawn"
)

// Application represents a talent's application to a project
type Application struct {
	ID          string `json:"id" gorm:"primaryKey"`
	ProjectID   string `json:"project_id" gorm:"index;not null"`
	TalentID    string `json:"talent_id" gorm:"index;not null"`

	// Application details
	CoverLetter string `json:"cover_letter"`
	ProposedRate int64 `json:"proposed_rate"`
	EstimatedDuration int `json:"estimated_duration"`

	// Attachments
	ResumeURL   string   `json:"resume_url"`
	PortfolioURLs []string `json:"portfolio_urls" gorm:"type:text[]"`

	// Status
	Status      ApplicationStatus `json:"status"`
	StatusReason string           `json:"status_reason,omitempty"`

	// Interview
	InterviewScheduledAt *time.Time `json:"interview_scheduled_at,omitempty"`
	InterviewNotes       string     `json:"interview_notes,omitempty"`

	// Timestamps
	SubmittedAt time.Time `json:"submitted_at"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName returns the table name for Application
func (Application) TableName() string {
	return "applications"
}
