// Package types provides type definitions for the talent module
package talent

import "time"

// Resume represents a talent's resume/profile
type Resume struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"uniqueIndex;not null"`
	Title     string    `json:"title"`
	Skills    []string  `json:"skills" gorm:"type:text[]"`
	Experience JSON     `json:"experience" gorm:"type:jsonb"`
	Status    string    `json:"status" gorm:"default:active"` // active, paused, closed
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Resume
func (Resume) TableName() string {
	return "talent_resumes"
}

// Match represents a match between project and resume
type Match struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	ProjectID string    `json:"project_id" gorm:"index;not null"`
	ResumeID  string    `json:"resume_id" gorm:"index;not null"`
	Status    string    `json:"status" gorm:"default:pending"` // pending, interview, offered, rejected
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for Match
func (Match) TableName() string {
	return "talent_matches"
}

// Hire represents a hire/employment record
type Hire struct {
	ID            uint64    `json:"id" gorm:"primaryKey"`
	ProjectID     string    `json:"project_id" gorm:"index;not null"`
	UserID        string    `json:"user_id" gorm:"index;not null"`
	SalaryAmount  int64     `json:"salary_amount" gorm:"not null"`
	TokenAmount   int64     `json:"token_amount" gorm:"default:0"`
	VestingDays   int       `json:"vesting_days" gorm:"default:30"`
	PaymentStatus string    `json:"payment_status" gorm:"default:pending"` // pending, paid, overdue
	NextPayment   time.Time `json:"next_payment"`
	CreatedAt     time.Time `json:"created_at"`
}

// TableName returns the table name for Hire
func (Hire) TableName() string {
	return "talent_hires"
}

// Payment represents a payment record
type Payment struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	UserID    string    `json:"user_id" gorm:"index;not null"`
	Amount    int64     `json:"amount" gorm:"not null"`
	Token     string    `json:"token" gorm:"default:AIZC"`
	Status    string    `json:"status" gorm:"default:pending"` // pending, completed, failed
	TxHash    string    `json:"tx_hash"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for Payment
func (Payment) TableName() string {
	return "talent_payments"
}

// Recruitment represents a recruitment record
type Recruitment struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	ProjectID   string    `json:"project_id" gorm:"index"`
	ResumeID    string    `json:"resume_id" gorm:"index"`
	Status      string    `json:"status" gorm:"default:pending"` // pending, hired, rejected
	SalaryAmount int64    `json:"salary_amount"`
	VestingDays int       `json:"vesting_days" gorm:"default:30"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for Recruitment
func (Recruitment) TableName() string {
	return "talent_recruitments"
}

// Report represents a report/analytics record
type Report struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Type        string    `json:"type" gorm:"not null"` // recruitments, payments, salary
	Period      string    `json:"period"`
	Data        JSON      `json:"data" gorm:"type:jsonb"`
	GeneratedAt time.Time `json:"generated_at"`
}

// TableName returns the table name for Report
func (Report) TableName() string {
	return "talent_reports"
}

// JSON is a custom type for JSON data
type JSON map[string]interface{}
