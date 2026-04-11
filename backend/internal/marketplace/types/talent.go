// Package types provides marketplace type definitions for different resource types
package types

import (
	"encoding/json"
	"time"
)

// TalentLevel represents talent experience levels
type TalentLevel string

const (
	// TalentLevelEntry - Entry level (0-2 years)
	TalentLevelEntry TalentLevel = "entry"
	// TalentLevelJunior - Junior level (2-4 years)
	TalentLevelJunior TalentLevel = "junior"
	// TalentLevelMid - Mid level (4-7 years)
	TalentLevelMid TalentLevel = "mid"
	// TalentLevelSenior - Senior level (7+ years)
	TalentLevelSenior TalentLevel = "senior"
	// TalentLevelExpert - Expert/Lead level (10+ years)
	TalentLevelExpert TalentLevel = "expert"
)

// TalentAvailability represents talent availability
type TalentAvailability string

const (
	// TalentAvailabilityFullTime - Available full-time
	TalentAvailabilityFullTime TalentAvailability = "full_time"
	// TalentAvailabilityPartTime - Available part-time
	TalentAvailabilityPartTime TalentAvailability = "part_time"
	// TalentAvailabilityContract - Available for contract
	TalentAvailabilityContract TalentAvailability = "contract"
	// TalentAvailabilityFreelance - Available for freelance
	TalentAvailabilityFreelance TalentAvailability = "freelance"
)

// TalentMetadata represents talent/freelancer specific metadata
type TalentMetadata struct {
	Title        string               `json:"title"`
	Level        TalentLevel          `json:"level"`
	Availability TalentAvailability   `json:"availability"`
	HourlyRate   int64                `json:"hourly_rate"` // in AIZC
	MonthlyRate  int64                `json:"monthly_rate,omitempty"`
	Skills       []TalentSkill        `json:"skills"`
	Experience   []WorkExperience     `json:"experience"`
	Education    []Education          `json:"education"`
	Portfolio    []PortfolioItem      `json:"portfolio"`
	Certifications []Certification    `json:"certifications,omitempty"`
	Languages    []Language           `json:"languages"`
	Timezone     string               `json:"timezone"`
	Location     string               `json:"location,omitempty"`
	Bio          string               `json:"bio"`
	Resume       string               `json:"resume,omitempty"`
	LinkedIn     string               `json:"linkedin,omitempty"`
	GitHub       string               `json:"github,omitempty"`
	Website      string               `json:"website,omitempty"`
	Stats        TalentStats          `json:"stats"`
}

// TalentSkill represents a talent's skill
type TalentSkill struct {
	Name        string `json:"name"`
	Level       int    `json:"level"` // 1-5
	YearsExp    int    `json:"years_exp"`
	Category    string `json:"category,omitempty"`
}

// WorkExperience represents work experience
type WorkExperience struct {
	Company     string    `json:"company"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	Current     bool      `json:"current"`
	Location    string    `json:"location,omitempty"`
}

// Education represents education background
type Education struct {
	Institution string    `json:"institution"`
	Degree      string    `json:"degree"`
	Field       string    `json:"field"`
	StartDate   time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	Current     bool      `json:"current"`
}

// PortfolioItem represents a portfolio item
type PortfolioItem struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	URL         string   `json:"url,omitempty"`
	Images      []string `json:"images,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
}

// Certification represents a certification
type Certification struct {
	Name        string    `json:"name"`
	Issuer      string    `json:"issuer"`
	IssueDate   time.Time `json:"issue_date"`
	ExpiryDate  *time.Time `json:"expiry_date,omitempty"`
	CredentialID string   `json:"credential_id,omitempty"`
	URL         string    `json:"url,omitempty"`
}

// Language represents a spoken language
type Language struct {
	Name     string `json:"name"`
	Level    string `json:"level"` // native, fluent, conversational, basic
}

// TalentStats represents talent statistics
type TalentStats struct {
	ProjectsCompleted int     `json:"projects_completed"`
	ProjectsInProgress int    `json:"projects_in_progress"`
	TotalEarnings     int64   `json:"total_earnings"`
	Rating            float64 `json:"rating"`
	ReviewCount       int     `json:"review_count"`
	OnTimeDelivery    float64 `json:"on_time_delivery"` // percentage
	RepeatClientRate  float64 `json:"repeat_client_rate"` // percentage
	ResponseTime      int     `json:"response_time_minutes"` // average response time
}

// ToJSON converts TalentMetadata to JSON
func (m *TalentMetadata) ToJSON() json.RawMessage {
	data, _ := json.Marshal(m)
	return data
}

// TalentMetadataFromJSON parses JSON to TalentMetadata
func TalentMetadataFromJSON(data json.RawMessage) (*TalentMetadata, error) {
	var metadata TalentMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}
