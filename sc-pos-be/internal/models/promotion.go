package models

import "time"

// Promotion represents a clinic promotional campaign and voucher code.
type Promotion struct {
	ID              string     `json:"id" db:"id"`
	Title           string     `json:"title" db:"title"`
	Subtitle        *string    `json:"subtitle,omitempty" db:"subtitle"`
	Description     *string    `json:"description,omitempty" db:"description"`
	BannerImageURL  *string    `json:"banner_image_url,omitempty" db:"banner_image_url"`
	TermsConditions *string    `json:"terms_conditions,omitempty" db:"terms_conditions"`
	PromoCode       string     `json:"promo_code" db:"promo_code"`
	DiscountType    string     `json:"discount_type" db:"discount_type"` // percentage | fixed_amount
	DiscountValue   float64    `json:"discount_value" db:"discount_value"`
	StartsAt        time.Time  `json:"starts_at" db:"starts_at"`
	EndsAt          time.Time  `json:"ends_at" db:"ends_at"`
	IsActive        bool       `json:"is_active" db:"is_active"`
	OrganizationID  string     `json:"organization_id,omitempty" db:"organization_id"`
	CreatedBy       *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedBy       *string    `json:"updated_by,omitempty" db:"updated_by"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}
