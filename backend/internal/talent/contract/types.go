// Package contract provides contract template and management functionality
package contract

import (
	"time"
)

// ContractTemplateStatus represents the status of a contract template
type ContractTemplateStatus string

const (
	TemplateStatusDraft    ContractTemplateStatus = "draft"
	TemplateStatusActive   ContractTemplateStatus = "active"
	TemplateStatusArchived ContractTemplateStatus = "archived"
)

// ContractTemplate represents a reusable contract template
type ContractTemplate struct {
	ID          string `json:"id" gorm:"primaryKey"`
	CreatorID   string `json:"creator_id" gorm:"index;not null"`
	Name        string `json:"name"`
	Description string `json:"description" gorm:"type:text"`
	Category    string `json:"category" gorm:"index"` // software, design, writing, etc.

	// Template content
	Title       string `json:"title"`
	Content     string `json:"content" gorm:"type:text"` // Full contract text with placeholders

	// Placeholders for dynamic content
	Placeholders []TemplatePlaceholder `json:"placeholders,omitempty" gorm:"foreignKey:TemplateID"`

	// Clauses
	Clauses []StandardClause `json:"clauses,omitempty" gorm:"many2many:template_clauses;"`

	// Status
	Status      ContractTemplateStatus `json:"status"`
	IsPublic    bool                   `json:"is_public" gorm:"default:false"`
	IsDefault   bool                   `json:"is_default" gorm:"default:false"` // Default template for category

	// Usage stats
	UsageCount  int `json:"usage_count" gorm:"default:0"`

	// Versioning
	Version     int    `json:"version" gorm:"default:1"`
	ParentID    string `json:"parent_id,omitempty"` // ID of template this was copied from

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for ContractTemplate
func (ContractTemplate) TableName() string {
	return "talent_contract_templates"
}

// IsActive checks if the template is active
func (t *ContractTemplate) IsActive() bool {
	return t.Status == TemplateStatusActive
}

// TemplatePlaceholder represents a placeholder in a contract template
type TemplatePlaceholder struct {
	ID         string `json:"id" gorm:"primaryKey"`
	TemplateID string `json:"template_id" gorm:"index;not null"`

	// Placeholder details
	Key         string `json:"key" gorm:"not null"`          // e.g., {{employer_name}}
	Label       string `json:"label"`                       // Human-readable label
	Description string `json:"description"`                 // Description of what to fill
	Type        string `json:"type"`                        // text, number, date, etc.
	Required    bool   `json:"required" gorm:"default:true"`
	DefaultValue string `json:"default_value,omitempty"`

	// Validation
	ValidationRegex string `json:"validation_regex,omitempty"`
	MinValue        *int64 `json:"min_value,omitempty"`
	MaxValue        *int64 `json:"max_value,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for TemplatePlaceholder
func (TemplatePlaceholder) TableName() string {
	return "talent_template_placeholders"
}

// StandardClause represents a standard contract clause
type StandardClause struct {
	ID          string `json:"id" gorm:"primaryKey"`
	Name        string `json:"name"`
	Category    string `json:"category" gorm:"index"` // payment, intellectual_property, confidentiality, etc.
	Title       string `json:"title"`
	Content     string `json:"content" gorm:"type:text"`
	Description string `json:"description" gorm:"type:text"`

	// Configuration
	IsOptional  bool `json:"is_optional" gorm:"default:false"`
	IsEditable  bool `json:"is_editable" gorm:"default:true"`

	// Usage
	UsageCount  int `json:"usage_count" gorm:"default:0"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for StandardClause
func (StandardClause) TableName() string {
	return "talent_standard_clauses"
}

// ContractInstance represents an instantiated contract from a template
type ContractInstance struct {
	ID         string `json:"id" gorm:"primaryKey"`
	TemplateID string `json:"template_id" gorm:"index"` // Can be empty if custom
	ProjectID  string `json:"project_id" gorm:"index;not null"`

	// Parties
	EmployerID string `json:"employer_id" gorm:"index;not null"`
	TalentID   string `json:"talent_id" gorm:"index;not null"`

	// Contract content
	Title   string `json:"title"`
	Content string `json:"content" gorm:"type:text"` // Final contract text with values filled

	// Filled values
	FilledValues []FilledValue `json:"filled_values,omitempty" gorm:"foreignKey:ContractID"`

	// Selected clauses
	SelectedClauses []SelectedClause `json:"selected_clauses,omitempty" gorm:"foreignKey:ContractID"`

	// Custom terms
	CustomTerms []CustomTerm `json:"custom_terms,omitempty" gorm:"foreignKey:ContractID"`

	// Status
	Status      string    `json:"status" gorm:"default:'draft'"` // draft, pending_signature, active, completed, cancelled

	// Signatures
	EmployerSignedAt *time.Time `json:"employer_signed_at,omitempty"`
	TalentSignedAt   *time.Time `json:"talent_signed_at,omitempty"`
	EmployerSignature string    `json:"employer_signature,omitempty"` // Signature hash
	TalentSignature   string    `json:"talent_signature,omitempty"`

	// Blockchain
	BlockchainTxHash string `json:"blockchain_tx_hash,omitempty"` // For immutable storage

	// Archive
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	ArchiveURL string     `json:"archive_url,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for ContractInstance
func (ContractInstance) TableName() string {
	return "talent_contract_instances"
}

// IsFullySigned checks if both parties have signed
func (c *ContractInstance) IsFullySigned() bool {
	return c.EmployerSignedAt != nil && c.TalentSignedAt != nil
}

// FilledValue represents a filled placeholder value
type FilledValue struct {
	ID            string `json:"id" gorm:"primaryKey"`
	ContractID    string `json:"contract_id" gorm:"index;not null"`
	PlaceholderID string `json:"placeholder_id" gorm:"index"`
	PlaceholderKey string `json:"placeholder_key"`
	Value         string `json:"value" gorm:"type:text"`
}

// TableName returns the table name for FilledValue
func (FilledValue) TableName() string {
	return "talent_filled_values"
}

// SelectedClause represents a clause selected for a contract
type SelectedClause struct {
	ID       string `json:"id" gorm:"primaryKey"`
	ContractID string `json:"contract_id" gorm:"index;not null"`
	ClauseID string `json:"clause_id" gorm:"index;not null"`

	// Customizations
	CustomContent string `json:"custom_content,omitempty" gorm:"type:text"` // If edited
	IsModified    bool   `json:"is_modified" gorm:"default:false"`
	Order         int    `json:"order"` // Order in contract
}

// TableName returns the table name for SelectedClause
func (SelectedClause) TableName() string {
	return "talent_selected_clauses"
}

// CustomTerm represents a custom term added to a contract
type CustomTerm struct {
	ID          string `json:"id" gorm:"primaryKey"`
	ContractID  string `json:"contract_id" gorm:"index;not null"`
	Title       string `json:"title"`
	Content     string `json:"content" gorm:"type:text"`
	Order       int    `json:"order"`
	CreatedAt   time.Time `json:"created_at"`
}

// TableName returns the table name for CustomTerm
func (CustomTerm) TableName() string {
	return "talent_custom_terms"
}

// ESignature represents an electronic signature
type ESignature struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	ContractID string    `json:"contract_id" gorm:"index;not null"`
	SignerID   string    `json:"signer_id" gorm:"index;not null"`

	// Signature details
	SignatureType string `json:"signature_type"` // digital, typed, drawn
	SignatureData string `json:"signature_data" gorm:"type:text"` // Signature image or typed text
	SignatureHash string `json:"signature_hash"` // Cryptographic hash

	// Verification
	IPAddress     string    `json:"ip_address"`
	UserAgent     string    `json:"user_agent"`
	SignedAt      time.Time `json:"signed_at"`

	// Legal
	ConsentText   string    `json:"consent_text" gorm:"type:text"` // "I agree to..."
	ConsentGiven  bool      `json:"consent_given"`

	CreatedAt time.Time `json:"created_at"`
}

// TableName returns the table name for ESignature
func (ESignature) TableName() string {
	return "talent_esignatures"
}

// ContractArchive represents an archived contract
type ContractArchive struct {
	ID         string    `json:"id" gorm:"primaryKey"`
	ContractID string    `json:"contract_id" gorm:"uniqueIndex;not null"`

	// Archive details
	ArchiveURL  string    `json:"archive_url"`
	FileHash    string    `json:"file_hash"` // SHA256 hash of archived file
	FileSize    int64     `json:"file_size"`
	Format      string    `json:"format"` // pdf, docx, etc.

	// Blockchain verification
	BlockchainTxHash string `json:"blockchain_tx_hash,omitempty"`
	BlockNumber      int64  `json:"block_number,omitempty"`

	// Metadata
	Version     int       `json:"version"`
	ArchivedBy  string    `json:"archived_by"`
	ArchivedAt  time.Time `json:"archived_at"`

	// Retrieval
	AccessCount int       `json:"access_count" gorm:"default:0"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

// TableName returns the table name for ContractArchive
func (ContractArchive) TableName() string {
	return "talent_contract_archives"
}
