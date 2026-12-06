package settings

import (
	"time"

	"github.com/sc-pos/backend/internal/models"
	"github.com/sc-pos/backend/internal/utils"
)

// Service is the public interface for the settings module business logic.
type Service interface {
	GetClinic(orgID string) (*models.ClinicSettings, error)
	GetClinicPublic(orgID string) (*models.ClinicSettings, error)
	UpdateClinic(req models.ClinicSettings, orgID, userByID string) (*models.ClinicSettings, error)
	UpdateBrandAsset(orgID, field, url string) (*models.ClinicSettings, error)
}

type service struct {
	repo *Repository
}

func NewService(repo ...*Repository) Service {
	if len(repo) > 0 {
		return &service{repo: repo[0]}
	}
	return &service{repo: NewRepository()}
}

func (s *service) GetClinic(orgID string) (*models.ClinicSettings, error) {
	settings, err := s.repo.GetClinic(orgID)
	if err != nil {
		return nil, err
	}
	if settings != nil {
		return settings, nil
	}
	defaults := defaultClinicSettings()
	if err := s.repo.Create(defaults, orgID); err != nil {
		return nil, err
	}
	return defaults, nil
}

// GetClinicPublic returns clinic settings for a resolved public organization
// without auto-creating a default row.
func (s *service) GetClinicPublic(orgID string) (*models.ClinicSettings, error) {
	return s.repo.GetClinic(orgID)
}

func (s *service) UpdateClinic(req models.ClinicSettings, orgID, userByID string) (*models.ClinicSettings, error) {
	current, err := s.GetClinic(orgID)
	if err != nil {
		return nil, err
	}
	mergeClinicSettings(current, req)
	if err := s.repo.Update(current.ID, current, userByID); err != nil {
		return nil, err
	}
	return s.GetClinic(orgID)
}

// UpdateBrandAsset persists only the logo_url or favicon_url field for the
// active organization. field must be "logo_url" or "favicon_url". An empty url
// clears the value so the frontend falls back to the bundled default asset.
func (s *service) UpdateBrandAsset(orgID, field, url string) (*models.ClinicSettings, error) {
	current, err := s.GetClinic(orgID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateBrandAsset(current.ID, field, url); err != nil {
		return nil, err
	}
	return s.GetClinic(orgID)
}

func defaultClinicSettings() *models.ClinicSettings {
	now := time.Now()
	clinicName := "Shasi Beauty Care"
	taxRate := 0.0
	taxInclusive := false
	enabled := true
	reminderHours := 24
	return &models.ClinicSettings{
		ID:                      utils.NewUUID(),
		ClinicName:              &clinicName,
		TaxRate:                 &taxRate,
		TaxInclusive:            &taxInclusive,
		LowStockAlerts:          &enabled,
		AppointmentReminders:    &enabled,
		ExpiryWarnings:          &enabled,
		ReminderHoursBefore:     &reminderHours,
		WhatsAppReminderEnabled: &enabled,
		EmailReminderEnabled:    &enabled,
		CreatedAt:               now,
		UpdatedAt:               now,
	}
}

func mergeClinicSettings(current *models.ClinicSettings, req models.ClinicSettings) {
	if req.ClinicName != nil {
		current.ClinicName = req.ClinicName
	}
	if req.Address != nil {
		current.Address = req.Address
	}
	if req.Phone != nil {
		current.Phone = req.Phone
	}
	if req.Email != nil {
		current.Email = req.Email
	}
	if req.TaxRate != nil {
		current.TaxRate = req.TaxRate
	}
	if req.TaxInclusive != nil {
		current.TaxInclusive = req.TaxInclusive
	}
	if req.LowStockAlerts != nil {
		current.LowStockAlerts = req.LowStockAlerts
	}
	if req.AppointmentReminders != nil {
		current.AppointmentReminders = req.AppointmentReminders
	}
	if req.ExpiryWarnings != nil {
		current.ExpiryWarnings = req.ExpiryWarnings
	}
	if req.ReminderHoursBefore != nil {
		current.ReminderHoursBefore = req.ReminderHoursBefore
	}
	if req.WhatsAppReminderEnabled != nil {
		current.WhatsAppReminderEnabled = req.WhatsAppReminderEnabled
	}
	if req.EmailReminderEnabled != nil {
		current.EmailReminderEnabled = req.EmailReminderEnabled
	}
	if req.WhatsAppBusinessPhoneID != nil {
		current.WhatsAppBusinessPhoneID = req.WhatsAppBusinessPhoneID
	}
	if req.InvoiceHeaderTitle != nil {
		current.InvoiceHeaderTitle = req.InvoiceHeaderTitle
	}
	if req.InvoiceHeaderDescription != nil {
		current.InvoiceHeaderDescription = req.InvoiceHeaderDescription
	}
	if req.InvoiceFooterText != nil {
		current.InvoiceFooterText = req.InvoiceFooterText
	}
	if req.WaInvoiceHeaderTitle != nil {
		current.WaInvoiceHeaderTitle = req.WaInvoiceHeaderTitle
	}
	if req.WaInvoiceHeaderDescription != nil {
		current.WaInvoiceHeaderDescription = req.WaInvoiceHeaderDescription
	}
	if req.WaInvoiceFooterText != nil {
		current.WaInvoiceFooterText = req.WaInvoiceFooterText
	}
	if req.MapsEmbedUrl != nil {
		current.MapsEmbedUrl = req.MapsEmbedUrl
	}
	if req.LogoURL != nil {
		current.LogoURL = req.LogoURL
	}
	if req.FaviconURL != nil {
		current.FaviconURL = req.FaviconURL
	}
}
