// Package marketplace provides marketplace functionality
package marketplace

import (
	"testing"
	"time"

	"gaas-platform/backend/internal/marketplace/models"
)

// TestResourceTypeConstants tests resource type constants
func TestResourceTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		resource models.ResourceType
		expected string
	}{
		{"Recipe", models.ResourceTypeRecipe, "recipe"},
		{"MCP", models.ResourceTypeMCP, "mcp"},
		{"API", models.ResourceTypeAPI, "api"},
		{"Skill", models.ResourceTypeSkill, "skill"},
		{"CLI", models.ResourceTypeCLI, "cli"},
		{"AIModel", models.ResourceTypeAIModel, "ai-model"},
		{"Talent", models.ResourceTypeTalent, "talent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.resource) != tt.expected {
				t.Errorf("ResourceType = %v, want %v", tt.resource, tt.expected)
			}
		})
	}
}

// TestResourceStatusConstants tests resource status constants
func TestResourceStatusConstants(t *testing.T) {
	tests := []struct {
		name     string
		status   models.ResourceStatus
		expected string
	}{
		{"Draft", models.ResourceStatusDraft, "draft"},
		{"Pending", models.ResourceStatusPending, "pending"},
		{"Approved", models.ResourceStatusApproved, "approved"},
		{"Rejected", models.ResourceStatusRejected, "rejected"},
		{"Suspended", models.ResourceStatusSuspended, "suspended"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("ResourceStatus = %v, want %v", tt.status, tt.expected)
			}
		})
	}
}

// TestPriceModelConstants tests price model constants
func TestPriceModelConstants(t *testing.T) {
	tests := []struct {
		name     string
		model    models.PriceModel
		expected string
	}{
		{"Free", models.PriceModelFree, "free"},
		{"OneTime", models.PriceModelOneTime, "one_time"},
		{"Subscription", models.PriceModelSubscription, "subscription"},
		{"Usage", models.PriceModelUsage, "usage"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.model) != tt.expected {
				t.Errorf("PriceModel = %v, want %v", tt.model, tt.expected)
			}
		})
	}
}

// TestTransactionTypeConstants tests transaction type constants
func TestTransactionTypeConstants(t *testing.T) {
	tests := []struct {
		name     string
		trans    models.TransactionType
		expected string
	}{
		{"Purchase", models.TransactionTypePurchase, "purchase"},
		{"Subscription", models.TransactionTypeSubscription, "subscription"},
		{"Refund", models.TransactionTypeRefund, "refund"},
		{"Usage", models.TransactionTypeUsage, "usage"},
		{"Payout", models.TransactionTypePayout, "payout"},
		{"PlatformFee", models.TransactionTypePlatformFee, "platform_fee"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.trans) != tt.expected {
				t.Errorf("TransactionType = %v, want %v", tt.trans, tt.expected)
			}
		})
	}
}

// TestTransactionStatusConstants tests transaction status constants
func TestTransactionStatusConstants(t *testing.T) {
	tests := []struct {
		name     string
		status   models.TransactionStatus
		expected string
	}{
		{"Pending", models.TransactionStatusPending, "pending"},
		{"Processing", models.TransactionStatusProcessing, "processing"},
		{"Completed", models.TransactionStatusCompleted, "completed"},
		{"Failed", models.TransactionStatusFailed, "failed"},
		{"Cancelled", models.TransactionStatusCancelled, "cancelled"},
		{"Refunded", models.TransactionStatusRefunded, "refunded"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("TransactionStatus = %v, want %v", tt.status, tt.expected)
			}
		})
	}
}

// TestReviewStatusConstants tests review status constants
func TestReviewStatusConstants(t *testing.T) {
	tests := []struct {
		name     string
		status   models.ReviewStatus
		expected string
	}{
		{"Pending", models.ReviewStatusPending, "pending"},
		{"Approved", models.ReviewStatusApproved, "approved"},
		{"Rejected", models.ReviewStatusRejected, "rejected"},
		{"Flagged", models.ReviewStatusFlagged, "flagged"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("ReviewStatus = %v, want %v", tt.status, tt.expected)
			}
		})
	}
}

// TestVersionStatusConstants tests version status constants
func TestVersionStatusConstants(t *testing.T) {
	tests := []struct {
		name     string
		status   models.VersionStatus
		expected string
	}{
		{"Draft", models.VersionStatusDraft, "draft"},
		{"Published", models.VersionStatusPublished, "published"},
		{"Deprecated", models.VersionStatusDeprecated, "deprecated"},
		{"Yanked", models.VersionStatusYanked, "yanked"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.status) != tt.expected {
				t.Errorf("VersionStatus = %v, want %v", tt.status, tt.expected)
			}
		})
	}
}

// TestNewResource tests creating a new resource
func TestNewResource(t *testing.T) {
	name := "Test Resource"
	resourceType := models.ResourceTypeSkill
	ownerID := "user-123"

	resource, err := models.NewResource(name, resourceType, ownerID)
	if err != nil {
		t.Fatalf("NewResource() error = %v", err)
	}

	if resource.Name != name {
		t.Errorf("Name = %v, want %v", resource.Name, name)
	}

	if resource.Type != resourceType {
		t.Errorf("Type = %v, want %v", resource.Type, resourceType)
	}

	if resource.OwnerID != ownerID {
		t.Errorf("OwnerID = %v, want %v", resource.OwnerID, ownerID)
	}

	if resource.Status != models.ResourceStatusDraft {
		t.Errorf("Status = %v, want %v", resource.Status, models.ResourceStatusDraft)
	}

	if resource.Slug == "" {
		t.Error("Slug should not be empty")
	}
}

// TestNewResourceValidation tests resource validation
func TestNewResourceValidation(t *testing.T) {
	tests := []struct {
		name        string
		resourceName string
		ownerID     string
		wantErr     bool
	}{
		{"Valid", "Test", "user-123", false},
		{"EmptyName", "", "user-123", true},
		{"EmptyOwner", "Test", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := models.NewResource(tt.resourceName, models.ResourceTypeSkill, tt.ownerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewResource() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestResourceValidate tests resource validation
func TestResourceValidate(t *testing.T) {
	tests := []struct {
		name    string
		resource *models.Resource
		wantErr bool
	}{
		{
			name: "Valid",
			resource: &models.Resource{
				Name:       "Test",
				OwnerID:    "user-123",
				Type:       models.ResourceTypeSkill,
				PriceModel: models.PriceModelFree,
			},
			wantErr: false,
		},
		{
			name: "EmptyName",
			resource: &models.Resource{
				Name:    "",
				OwnerID: "user-123",
				Type:    models.ResourceTypeSkill,
			},
			wantErr: true,
		},
		{
			name: "EmptyOwner",
			resource: &models.Resource{
				Name:    "Test",
				OwnerID: "",
				Type:    models.ResourceTypeSkill,
			},
			wantErr: true,
		},
		{
			name: "EmptyType",
			resource: &models.Resource{
				Name:    "Test",
				OwnerID: "user-123",
				Type:    "",
			},
			wantErr: true,
		},
		{
			name: "InvalidPriceModel",
			resource: &models.Resource{
				Name:       "Test",
				OwnerID:    "user-123",
				Type:       models.ResourceTypeSkill,
				PriceModel: "invalid",
			},
			wantErr: true,
		},
		{
			name: "NegativePrice",
			resource: &models.Resource{
				Name:       "Test",
				OwnerID:    "user-123",
				Type:       models.ResourceTypeSkill,
				PriceModel: models.PriceModelOneTime,
				Price:      -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.resource.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestResourceCanBePurchased tests the CanBePurchased method
func TestResourceCanBePurchased(t *testing.T) {
	tests := []struct {
		name     string
		resource *models.Resource
		expected bool
	}{
		{
			name: "Approved with price",
			resource: &models.Resource{
				Status:    models.ResourceStatusApproved,
				PriceModel: models.PriceModelOneTime,
				Price:     100,
			},
			expected: true,
		},
		{
			name: "Free resource",
			resource: &models.Resource{
				Status:    models.ResourceStatusApproved,
				PriceModel: models.PriceModelFree,
			},
			expected: false,
		},
		{
			name: "Draft resource",
			resource: &models.Resource{
				Status:    models.ResourceStatusDraft,
				PriceModel: models.PriceModelOneTime,
				Price:     100,
			},
			expected: false,
		},
		{
			name: "Pending resource",
			resource: &models.Resource{
				Status:    models.ResourceStatusPending,
				PriceModel: models.PriceModelOneTime,
				Price:     100,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.resource.CanBePurchased()
			if result != tt.expected {
				t.Errorf("CanBePurchased() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestResourceUpdateRating tests the UpdateRating method
func TestResourceUpdateRating(t *testing.T) {
	tests := []struct {
		name           string
		initialRating  float64
		initialCount   int
		newRating      int
		expectedRating float64
		expectedCount  int
	}{
		{
			name:           "First review",
			initialRating:  0,
			initialCount:   0,
			newRating:      5,
			expectedRating: 5.0,
			expectedCount:  1,
		},
		{
			name:           "Second review",
			initialRating:  5.0,
			initialCount:   1,
			newRating:      3,
			expectedRating: 4.0,
			expectedCount:  2,
		},
		{
			name:           "Third review",
			initialRating:  4.0,
			initialCount:   2,
			newRating:      4,
			expectedRating: 4.0,
			expectedCount:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource := &models.Resource{
				Rating:      tt.initialRating,
				ReviewCount: tt.initialCount,
			}
			resource.UpdateRating(tt.newRating)

			if resource.Rating != tt.expectedRating {
				t.Errorf("Rating = %v, want %v", resource.Rating, tt.expectedRating)
			}
			if resource.ReviewCount != tt.expectedCount {
				t.Errorf("ReviewCount = %v, want %v", resource.ReviewCount, tt.expectedCount)
			}
		})
	}
}

// TestIsValidSemver tests semantic version validation
func TestIsValidSemver(t *testing.T) {
	tests := []struct {
		version string
		valid   bool
	}{
		{"1.0.0", true},
		{"0.1.0", true},
		{"0.0.1", true},
		{"1.2.3", true},
		{"1.0.0-alpha", true},
		{"1.0.0-alpha.1", true},
		{"1.0.0+build", true},
		{"1.0.0-alpha+build", true},
		{"v1.0.0", true},
		{"1.0", false},
		{"1", false},
		{"", false},
		{"1.0.0.0", false},
		{"a.b.c", false},
	}

	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			result := models.IsValidSemver(tt.version)
			if result != tt.valid {
				t.Errorf("IsValidSemver(%q) = %v, want %v", tt.version, result, tt.valid)
			}
		})
	}
}

// TestCompareSemver tests semantic version comparison
func TestCompareSemver(t *testing.T) {
	tests := []struct {
		v1       string
		v2       string
		expected int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "1.0.1", -1},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0", "1.1.0", -1},
		{"1.1.0", "1.0.0", 1},
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0", "1.0.0-alpha", 1},
	}

	for _, tt := range tests {
		t.Run(tt.v1+"_vs_"+tt.v2, func(t *testing.T) {
			result := models.CompareSemver(tt.v1, tt.v2)
			if result != tt.expected {
				t.Errorf("CompareSemver(%q, %q) = %v, want %v", tt.v1, tt.v2, result, tt.expected)
			}
		})
	}
}

// TestIncrementVersion tests version increment functions
func TestIncrementVersion(t *testing.T) {
	tests := []struct {
		name     string
		version  string
		fn       func(string) (string, error)
		expected string
		wantErr  bool
	}{
		{"IncrementPatch", "1.0.0", models.IncrementPatch, "1.0.1", false},
		{"IncrementMinor", "1.0.0", models.IncrementMinor, "1.1.0", false},
		{"IncrementMajor", "1.0.0", models.IncrementMajor, "2.0.0", false},
		{"InvalidVersion", "invalid", models.IncrementPatch, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.fn(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("Increment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if result != tt.expected {
				t.Errorf("Increment() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestReviewIsValidRating tests review rating validation
func TestReviewIsValidRating(t *testing.T) {
	tests := []struct {
		name     string
		rating   int
		expected bool
	}{
		{"Valid1", 1, true},
		{"Valid3", 3, true},
		{"Valid5", 5, true},
		{"Invalid0", 0, false},
		{"Invalid6", 6, false},
		{"InvalidNegative", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review := &models.Review{Rating: tt.rating}
			result := review.IsValidRating()
			if result != tt.expected {
				t.Errorf("IsValidRating() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestReviewGetHelpfulnessScore tests helpfulness score calculation
func TestReviewGetHelpfulnessScore(t *testing.T) {
	tests := []struct {
		name       string
		helpful    int
		notHelpful int
		expected   int
	}{
		{"Positive", 10, 2, 8},
		{"Negative", 2, 10, -8},
		{"Zero", 5, 5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			review := &models.Review{
				Helpful:    tt.helpful,
				NotHelpful: tt.notHelpful,
			}
			result := review.GetHelpfulnessScore()
			if result != tt.expected {
				t.Errorf("GetHelpfulnessScore() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestTransactionIsCompleted tests transaction completion check
func TestTransactionIsCompleted(t *testing.T) {
	tests := []struct {
		name     string
		status   models.TransactionStatus
		expected bool
	}{
		{"Completed", models.TransactionStatusCompleted, true},
		{"Pending", models.TransactionStatusPending, false},
		{"Failed", models.TransactionStatusFailed, false},
		{"Refunded", models.TransactionStatusRefunded, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := &models.Transaction{Status: tt.status}
			result := transaction.IsCompleted()
			if result != tt.expected {
				t.Errorf("IsCompleted() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestTransactionIsPending tests transaction pending check
func TestTransactionIsPending(t *testing.T) {
	tests := []struct {
		name     string
		status   models.TransactionStatus
		expected bool
	}{
		{"Pending", models.TransactionStatusPending, true},
		{"Processing", models.TransactionStatusProcessing, true},
		{"Completed", models.TransactionStatusCompleted, false},
		{"Failed", models.TransactionStatusFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction := &models.Transaction{Status: tt.status}
			result := transaction.IsPending()
			if result != tt.expected {
				t.Errorf("IsPending() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestResourceAccessIsValid tests resource access validity
func TestResourceAccessIsValid(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-24 * time.Hour)

	tests := []struct {
		name     string
		expires  *time.Time
		expected bool
	}{
		{"NoExpiry", nil, true},
		{"FutureExpiry", &future, true},
		{"PastExpiry", &past, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access := &models.ResourceAccess{ExpiresAt: tt.expires}
			result := access.IsValid()
			if result != tt.expected {
				t.Errorf("IsValid() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// TestReviewSummaryDistribution tests rating distribution calculation
func TestReviewSummaryDistribution(t *testing.T) {
	summary := &models.ReviewSummary{
		TotalReviews:   100,
		FiveStarCount:  50,
		FourStarCount:  30,
		ThreeStarCount: 15,
		TwoStarCount:   4,
		OneStarCount:   1,
	}

	distribution := summary.Distribution()

	if distribution[5] != 50.0 {
		t.Errorf("Five star distribution = %v, want 50.0", distribution[5])
	}
	if distribution[4] != 30.0 {
		t.Errorf("Four star distribution = %v, want 30.0", distribution[4])
	}
	if distribution[3] != 15.0 {
		t.Errorf("Three star distribution = %v, want 15.0", distribution[3])
	}
	if distribution[2] != 4.0 {
		t.Errorf("Two star distribution = %v, want 4.0", distribution[2])
	}
	if distribution[1] != 1.0 {
		t.Errorf("One star distribution = %v, want 1.0", distribution[1])
	}
}

// TestReviewSummaryDistributionZeroTotal tests distribution with zero total
func TestReviewSummaryDistributionZeroTotal(t *testing.T) {
	summary := &models.ReviewSummary{
		TotalReviews: 0,
	}

	distribution := summary.Distribution()

	for i := 1; i <= 5; i++ {
		if distribution[i] != 0.0 {
			t.Errorf("Distribution[%d] = %v, want 0.0", i, distribution[i])
		}
	}
}
