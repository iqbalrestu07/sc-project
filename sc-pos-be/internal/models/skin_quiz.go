package models

import "time"

// QuizScenario groups a set of quiz questions and recommendation rules so
// clinics can maintain multiple quiz flows and activate one at a time.
type QuizScenario struct {
	ID             string     `json:"id" db:"id"`
	Name           string     `json:"name" db:"name"`
	Description    *string    `json:"description,omitempty" db:"description"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	OrganizationID string     `json:"organization_id,omitempty" db:"organization_id"`
	QuestionCount  int        `json:"question_count,omitempty" db:"-"`
	RuleCount      int        `json:"rule_count,omitempty" db:"-"`
	CreatedBy      *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy      *string    `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// QuizQuestion represents one step in the dynamic Skin Quiz.
type QuizQuestion struct {
	ID             string       `json:"id" db:"id"`
	ScenarioID     *string      `json:"scenario_id,omitempty" db:"scenario_id"`
	StepOrder      int          `json:"step_order" db:"step_order"`
	QuestionText   string       `json:"question_text" db:"question_text"`
	Subtitle       *string      `json:"subtitle,omitempty" db:"subtitle"`
	IsActive       bool         `json:"is_active" db:"is_active"`
	OrganizationID string       `json:"organization_id,omitempty" db:"organization_id"`
	CreatedBy      *string      `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy      *string      `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt      *time.Time   `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt      time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at" db:"updated_at"`
	Options        []QuizOption `json:"options,omitempty" db:"-"`
}

// QuizOption represents an answer choice that maps to a condition tag.
type QuizOption struct {
	ID          string    `json:"id" db:"id"`
	QuestionID  string    `json:"question_id" db:"question_id"`
	Label       string    `json:"label" db:"label"`
	Description *string   `json:"description,omitempty" db:"description"`
	IconName    *string   `json:"icon_name,omitempty" db:"icon_name"`
	TagKey      string    `json:"tag_key" db:"tag_key"`
	SortOrder   int       `json:"sort_order" db:"sort_order"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// QuizRecommendationRule maps selected condition tags to a clinic service.
type QuizRecommendationRule struct {
	ID                   string                `json:"id" db:"id"`
	ScenarioID           *string               `json:"scenario_id,omitempty" db:"scenario_id"`
	Name                 string                `json:"name" db:"name"`
	Priority             int                   `json:"priority" db:"priority"`
	RequiredTags         []string              `json:"required_tags" db:"required_tags"`
	RecommendedServiceID string                `json:"recommended_service_id" db:"recommended_service_id"`
	CustomHeadline       string                `json:"custom_headline" db:"custom_headline"`
	CustomReason         string                `json:"custom_reason" db:"custom_reason"`
	PromoCode            *string               `json:"promo_code,omitempty" db:"promo_code"`
	IsFallback           bool                  `json:"is_fallback" db:"is_fallback"`
	IsActive             bool                  `json:"is_active" db:"is_active"`
	OrganizationID       string                `json:"organization_id,omitempty" db:"organization_id"`
	CreatedBy            *string               `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy            *string               `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt            *time.Time            `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt            time.Time             `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time             `json:"updated_at" db:"updated_at"`
	Service              *PublicLandingService `json:"service,omitempty" db:"-"`
}

// QuizSubmission records a public Skin Quiz completion.
type QuizSubmission struct {
	ID                   string    `json:"id" db:"id"`
	ScenarioID           *string   `json:"scenario_id,omitempty" db:"scenario_id"`
	SessionToken         *string   `json:"session_token,omitempty" db:"session_token"`
	SelectedTags         []string  `json:"selected_tags" db:"selected_tags"`
	MatchedRuleID        *string   `json:"matched_rule_id,omitempty" db:"matched_rule_id"`
	RecommendedServiceID *string   `json:"recommended_service_id,omitempty" db:"recommended_service_id"`
	OrganizationID       string    `json:"organization_id,omitempty" db:"organization_id"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

// QuizAnalytics summarizes Skin Quiz usage and booking conversion.
type QuizAnalytics struct {
	TotalSubmissions    int64            `json:"total_submissions"`
	ConvertedBookings   int64            `json:"converted_bookings"`
	ConversionRatePct   float64          `json:"conversion_rate_pct"`
	TopTags             []QuizTagStat    `json:"top_tags"`
	TopRecommendedNames []QuizServiceStat `json:"top_recommended_services"`
}

// QuizTagStat counts occurrences of a tag across submissions.
type QuizTagStat struct {
	TagKey string `json:"tag_key"`
	Count  int64  `json:"count"`
}

// QuizServiceStat counts how often a service was recommended.
type QuizServiceStat struct {
	ServiceID   string `json:"service_id"`
	ServiceName string `json:"service_name"`
	Count       int64  `json:"count"`
}
