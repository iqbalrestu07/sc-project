package models

import "time"

// Service represents clinic service/treatment
type Service struct {
	ID              string  `json:"id" db:"id"`
	Name            string  `json:"name" db:"name"`
	CategoryID      *string `json:"category_id" db:"category_id"`
	Description     *string `json:"description" db:"description"`
	DurationMinutes int     `json:"duration_minutes" db:"duration_minutes"`
	BasePrice       float64 `json:"base_price" db:"base_price"`
	// Handling commission: earned when staff is PIC / mengerjakan tindakan (always).
	DoctorCommissionType     string  `json:"doctor_commission_type" db:"doctor_commission_type"` // percentage | fixed
	DoctorCommissionValue    float64 `json:"doctor_commission_value" db:"doctor_commission_value"`
	TherapistCommissionType  string  `json:"therapist_commission_type" db:"therapist_commission_type"`
	TherapistCommissionValue float64 `json:"therapist_commission_value" db:"therapist_commission_value"`
	// Offering commission: earned only when staff offers the service and patient agrees.
	DoctorOfferingCommissionType     *string  `json:"doctor_offering_commission_type,omitempty" db:"doctor_offering_commission_type"`
	DoctorOfferingCommissionValue    *float64 `json:"doctor_offering_commission_value,omitempty" db:"doctor_offering_commission_value"`
	TherapistOfferingCommissionType  *string  `json:"therapist_offering_commission_type,omitempty" db:"therapist_offering_commission_type"`
	TherapistOfferingCommissionValue *float64 `json:"therapist_offering_commission_value,omitempty" db:"therapist_offering_commission_value"`
	// OfferingPrice: harga situasional saat pasien menerima penawaran offering dari terapis.
	// Jika NULL, harga offering = base_price (tidak ada harga khusus offering).
	OfferingPrice  *float64         `json:"offering_price,omitempty" db:"offering_price"`
	RequiresDoctor bool             `json:"requires_doctor" db:"requires_doctor"`
	IsActive       bool             `json:"is_active" db:"is_active"`
	Slug           *string          `json:"slug,omitempty" db:"slug"`
	Subtitle       *string          `json:"subtitle,omitempty" db:"subtitle"`
	LandingCategory *string         `json:"landing_category,omitempty" db:"landing_category"`
	IconKey        *string          `json:"icon_key,omitempty" db:"icon_key"`
	IsFeatured     bool             `json:"is_featured" db:"is_featured"`
	ShowOnLanding  bool             `json:"show_on_landing" db:"show_on_landing"`
	SortOrder      int              `json:"sort_order" db:"sort_order"`
	CreatedBy      *string          `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy      *string          `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt      *time.Time       `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt      time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at" db:"updated_at"`
	Category       *ServiceCategory `json:"category,omitempty" db:"-"`
}

// PublicLandingService exposes clinic service metadata for the public landing page
// without exposing internal pricing fields.
type PublicLandingService struct {
	ID              string  `json:"id"`
	Slug            *string `json:"slug,omitempty"`
	Name            string  `json:"name"`
	Subtitle        *string `json:"subtitle,omitempty"`
	LandingCategory *string `json:"landing_category,omitempty"`
	CategoryName    *string `json:"category_name,omitempty"`
	Description     *string `json:"description,omitempty"`
	DurationMinutes int     `json:"duration_minutes"`
	IconKey         *string `json:"icon_key,omitempty"`
	IsFeatured      bool    `json:"is_featured"`
	SortOrder       int     `json:"sort_order"`
}

// ServiceCategory represents service categories
type ServiceCategory struct {
	ID          string     `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description" db:"description"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedBy   *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy   *string    `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}
