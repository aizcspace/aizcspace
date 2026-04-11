// Package types provides type definitions for the talent module
package types

import (
	"time"
)

// TalentStatus represents the status of a talent
type TalentStatus string

const (
	TalentStatusPending   TalentStatus = "pending"
	TalentStatusActive    TalentStatus = "active"
	TalentStatusSuspended TalentStatus = "suspended"
	TalentStatusInactive  TalentStatus = "inactive"
)

// Skill represents a skill with proficiency level
type Skill struct {
	Name        string `json:"name" gorm:"primaryKey"`
	Proficiency int    `json:"proficiency"` // 1-5
	Years       int    `json:"years"`       // years of experience
}

// Language represents a programming language
type Language struct {
	Name    string `json:"name"`
	Level   string `json:"level"`   // beginner, intermediate, advanced, expert
	Years   int    `json:"years"`
}

// Experience represents work experience
type Experience struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	TalentID    string    `json:"talent_id" gorm:"index"`
	Company     string    `json:"company"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	IsCurrent   bool      `json:"is_current"`
	Location    string    `json:"location"`
}

// Education represents educational background
type Education struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	TalentID    string    `json:"talent_id" gorm:"index"`
	Institution string    `json:"institution"`
	Degree      string    `json:"degree"`
	Field       string    `json:"field"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	GPA         float64   `json:"gpa,omitempty"`
}

// PortfolioProject represents a portfolio project
type PortfolioProject struct {
	ID          string   `json:"id" gorm:"primaryKey"`
	TalentID    string   `json:"talent_id" gorm:"index"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	URL         string   `json:"url,omitempty"`
	ImageURL    string   `json:"image_url,omitempty"`
	Tags        []string `json:"tags" gorm:"type:text[]"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
}

// TableName returns the table name for PortfolioProject
func (PortfolioProject) TableName() string {
	return "portfolio_projects"
}

// Talent represents a talent profile
type Talent struct {
	ID              string        `json:"id" gorm:"primaryKey"`
	UserID          string        `json:"user_id" gorm:"uniqueIndex;not null"`
	Name            string        `json:"name"`
	Title           string        `json:"title"`           // AI Engineer, ML Engineer, etc.
	Bio             string        `json:"bio"`
	Avatar          string        `json:"avatar"`
	Location        string        `json:"location"`
	Email           string        `json:"email"`
	Phone           string        `json:"phone"`
	Website         string        `json:"website"`
	LinkedIn        string        `json:"linkedin"`
	GitHub          string        `json:"github"`

	// Skills
	Skills        []Skill    `json:"skills" gorm:"type:jsonb"`
	PrimarySkills []string   `json:"primary_skills" gorm:"type:text[]"`
	Languages     []Language `json:"languages" gorm:"type:jsonb"`
	Frameworks    []string   `json:"frameworks" gorm:"type:text[]"`

	// Experience & Education
	TotalYears  int           `json:"total_years"`
	Experiences []Experience  `json:"experiences,omitempty" gorm:"foreignKey:TalentID"`
	Educations  []Education   `json:"educations,omitempty" gorm:"foreignKey:TalentID"`

	// Portfolio
	Portfolio []PortfolioProject `json:"portfolio,omitempty" gorm:"foreignKey:TalentID"`

	// Work preferences
	HourlyRate    int64    `json:"hourly_rate"`    // in AIZC
	Availability  string   `json:"availability"`   // full-time, part-time, contract
	RemoteOnly    bool     `json:"remote_only"`
	Relocation    bool     `json:"relocation"`
	PreferredRoles []string `json:"preferred_roles" gorm:"type:text[]"`

	// Reputation
	ReputationScore float64 `json:"reputation_score"`
	CompletedJobs   int     `json:"completed_jobs"`
	TotalEarnings   int64   `json:"total_earnings"`

	// Status
	Status      TalentStatus `json:"status"`
	VerifiedAt  *time.Time   `json:"verified_at,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TableName returns the table name for Talent
func (Talent) TableName() string {
	return "talents"
}

// IsAvailable checks if the talent is available for work
func (t *Talent) IsAvailable() bool {
	return t.Status == TalentStatusActive
}

// CalculateMatchScore calculates a match score for a project
func (t *Talent) CalculateMatchScore(requiredSkills []string) float64 {
	if len(requiredSkills) == 0 {
		return 0
	}

	matchedSkills := 0
	skillMap := make(map[string]bool)
	for _, skill := range t.Skills {
		skillMap[skill.Name] = true
	}

	for _, reqSkill := range requiredSkills {
		if skillMap[reqSkill] {
			matchedSkills++
		}
	}

	return float64(matchedSkills) / float64(len(requiredSkills))
}
