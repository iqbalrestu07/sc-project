package appointment

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sc-pos/backend/internal/cache"
	"github.com/sc-pos/backend/internal/models"
	promotionModule "github.com/sc-pos/backend/internal/modules/promotion"
	serviceModule "github.com/sc-pos/backend/internal/modules/service"
	"github.com/sc-pos/backend/internal/modules/transaction"
	"github.com/sc-pos/backend/internal/utils"
)

var ErrNotFound = errors.New("appointment not found")
var ErrInvalidBooking = errors.New("invalid booking input")
var ErrInvalidPromo = errors.New("promo code is invalid or expired")
var ErrSlotUnavailable = errors.New("selected time slot is no longer available")

// ErrTransactionPaid is returned when an appointment cannot be cancelled
// because its linked transaction has already been paid.
var ErrTransactionPaid = errors.New("cannot cancel appointment: linked transaction is already paid")

const landingOverviewTTL = 5 * time.Minute

var defaultClinicSlotTimes = []string{
	"09:00", "10:00", "11:00", "12:00", "13:00", "14:00",
	"15:00", "16:00", "17:00", "18:00", "19:00", "20:00",
}

type AvailableSlotItem struct {
	Time      string `json:"time"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

type PublicLandingOverview struct {
	Services    []models.PublicLandingService `json:"services"`
	Promotions  []models.Promotion            `json:"promotions"`
	ClinicSlots []string                      `json:"clinic_slots"`
}

type PublicBookingRequest struct {
	ServiceID        string  `json:"service_id" binding:"required"`
	QuizSubmissionID *string `json:"quiz_submission_id"`
	PromoCode        *string `json:"promo_code"`
	PatientName      string  `json:"patient_name" binding:"required"`
	PatientPhone     string  `json:"patient_phone" binding:"required"`
	PreferredDate    string  `json:"preferred_date" binding:"required"` // YYYY-MM-DD
	PreferredTime    string  `json:"preferred_time" binding:"required"` // HH:MM
	Notes            *string `json:"notes"`
}

type PublicBookingTicket struct {
	ID              string    `json:"id"`
	BookingCode     string    `json:"booking_code"`
	ServiceID       string    `json:"service_id"`
	ServiceName     string    `json:"service_name"`
	DurationMinutes int       `json:"duration_minutes"`
	PreferredDate   string    `json:"preferred_date"`
	PreferredTime   string    `json:"preferred_time"`
	ScheduledAt     time.Time `json:"scheduled_at"`
	PatientName     string    `json:"patient_name"`
	PatientPhone    string    `json:"patient_phone"`
	PromoCode       *string   `json:"promo_code,omitempty"`
	Notes           *string   `json:"notes,omitempty"`
	Status          string    `json:"status"`
}

// Service is the public interface for the appointment module business logic.
type Service interface {
	List(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error)
	ListAll(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error)
	Get(id, orgID string) (*AppointmentWithRelations, error)
	Create(req models.Appointment, userID *string, orgID string) (*AppointmentWithRelations, error)
	Update(id, orgID, userID string, req models.Appointment) (*AppointmentWithRelations, error)
	UpdateStatus(id, status, orgID, userID string) (*AppointmentWithRelations, error)
	Delete(id, orgID, userID string) error
	Cancel(id, orgID, userID string) (*AppointmentWithRelations, error)
	GetServicesByAppointment(appointmentID string) ([]string, error)
	GetServicesByAppointments(appointmentIDs []string) (map[string][]string, error)
	GetPublicLandingOverview(orgID string) (*PublicLandingOverview, error)
	GetAvailableSlots(orgID, dateStr, serviceID string) ([]AvailableSlotItem, error)
	CreatePublicBooking(orgID string, req PublicBookingRequest) (*PublicBookingTicket, error)
	ListPublicServices(orgID string) ([]PublicServiceSummary, error)
	CreatePublicQuickBooking(orgID string, req PublicQuickBookingRequest) (*AppointmentWithRelations, error)
}

type service struct {
	repo      *Repository
	txRepo    *transaction.Repository
	svcRepo   *serviceModule.Repository
	promoRepo *promotionModule.Repository
}

func NewService(repo ...*Repository) Service {
	r := NewRepository()
	if len(repo) > 0 {
		r = repo[0]
	}
	return &service{
		repo:      r,
		txRepo:    transaction.NewRepository(),
		svcRepo:   serviceModule.NewRepository(),
		promoRepo: promotionModule.NewRepository(),
	}
}

func (s *service) List(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error) {
	return s.repo.List(orgID, start, end)
}

func (s *service) ListAll(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error) {
	return s.repo.ListAll(orgID, start, end)
}

func (s *service) Get(id, orgID string) (*AppointmentWithRelations, error) {
	appointment, err := s.repo.Get(id, orgID)
	if err != nil {
		return nil, err
	}
	if appointment == nil {
		return nil, ErrNotFound
	}
	return appointment, nil
}

func (s *service) Create(req models.Appointment, userID *string, orgID string) (*AppointmentWithRelations, error) {
	now := time.Now()
	req.ID = utils.NewUUID()
	req.CreatedBy = userID
	req.CreatedAt = now
	req.UpdatedAt = now
	if req.Status == "" {
		req.Status = "scheduled"
	}
	if req.Source == "" {
		req.Source = "appointment"
	}
	// Treat all appointment times as Asia/Jakarta wall-clock before storing.
	req.ScheduledAt = utils.ToJakarta(req.ScheduledAt)
	if err := s.repo.Create(&req, orgID); err != nil {
		return nil, err
	}
	return s.Get(req.ID, orgID)
}

func (s *service) Update(id, orgID, userID string, req models.Appointment) (*AppointmentWithRelations, error) {
	current, err := s.Get(id, orgID)
	if err != nil {
		return nil, err
	}
	if req.PatientID == "" {
		req.PatientID = current.PatientID
	}
	if req.ServiceID == "" {
		req.ServiceID = current.ServiceID
	}
	if req.ScheduledAt.IsZero() {
		req.ScheduledAt = current.ScheduledAt
	} else {
		req.ScheduledAt = utils.ToJakarta(req.ScheduledAt)
	}
	if req.Status == "" {
		req.Status = current.Status
	}
	if req.DoctorID == nil {
		req.DoctorID = current.DoctorID
	}
	if req.TherapistID == nil {
		req.TherapistID = current.TherapistID
	}
	if req.DurationMinutes == nil {
		req.DurationMinutes = current.DurationMinutes
	}
	if req.Notes == nil {
		req.Notes = current.Notes
	}
	if userID != "" {
		req.UpdatedBy = &userID
	}
	if err := s.repo.Update(id, &req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.Get(id, orgID)
}

func (s *service) Delete(id, orgID, userID string) error {
	if err := s.repo.Delete(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// Cancel cancels an appointment and its linked draft transaction (if any).
// If the linked transaction is already paid/partial/refunded, the cancellation
// is refused with ErrTransactionPaid — paid sales must be preserved.
func (s *service) Cancel(id, orgID, userID string) (*AppointmentWithRelations, error) {
	// Verify the appointment exists and belongs to the org.
	current, err := s.Get(id, orgID)
	if err != nil {
		return nil, err
	}
	// Already cancelled — idempotent no-op.
	if current.Status == "cancelled" {
		return current, nil
	}

	// Cancel linked draft transaction (if any).
	cancelledTxID, blocked, err := s.txRepo.CancelByAppointment(id, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel linked transaction: %w", err)
	}
	if blocked {
		return nil, ErrTransactionPaid
	}
	_ = cancelledTxID // transaction was cancelled (or none existed)

	// Soft-delete + set status = cancelled on the appointment.
	if err := s.repo.Delete(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.Get(id, orgID)
}

func (s *service) GetServicesByAppointment(appointmentID string) ([]string, error) {
	return s.repo.GetServicesByAppointment(appointmentID)
}

func (s *service) GetServicesByAppointments(appointmentIDs []string) (map[string][]string, error) {
	return s.repo.GetServicesByAppointments(appointmentIDs)
}

func (s *service) ListPublicServices(orgID string) ([]PublicServiceSummary, error) {
	return s.repo.ListPublicServices(orgID)
}

func (s *service) CreatePublicQuickBooking(orgID string, req PublicQuickBookingRequest) (*AppointmentWithRelations, error) {
	return s.repo.CreatePublicQuickBooking(orgID, req)
}

// UpdateStatus updates only the status field of an appointment.
// Used by the queue page to move patients between antrian → dilayani → selesai.
func (s *service) UpdateStatus(id, status, orgID, userID string) (*AppointmentWithRelations, error) {
	if err := s.repo.UpdateStatus(id, status, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.Get(id, orgID)
}

func (s *service) GetPublicLandingOverview(orgID string) (*PublicLandingOverview, error) {
	cacheKey := "landing:" + orgID + ":overview"
	if cached, ok := cache.Default().Get(cacheKey); ok {
		if ov, ok := cached.(*PublicLandingOverview); ok {
			return ov, nil
		}
	}

	services, err := s.svcRepo.ListPublicLanding(orgID)
	if err != nil {
		return nil, err
	}
	promos, err := s.promoRepo.ListActive(orgID, utils.ToJakarta(time.Now()))
	if err != nil {
		return nil, err
	}

	overview := &PublicLandingOverview{
		Services:    services,
		Promotions:  promos,
		ClinicSlots: defaultClinicSlotTimes,
	}
	cache.Default().Set(cacheKey, overview, landingOverviewTTL)
	return overview, nil
}

func (s *service) GetAvailableSlots(orgID, dateStr, serviceID string) ([]AvailableSlotItem, error) {
	day, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), utils.JakartaLocation)
	if err != nil {
		return nil, ErrInvalidBooking
	}

	duration := 60
	if strings.TrimSpace(serviceID) != "" {
		if svc, err := s.svcRepo.GetPublicLandingByID(serviceID, orgID); err == nil && svc != nil && svc.DurationMinutes > 0 {
			duration = svc.DurationMinutes
		}
	}

	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, utils.JakartaLocation)
	dayEnd := dayStart.Add(24 * time.Hour)
	booked, err := s.repo.GetBookedRangesForDate(orgID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}

	nowJakarta := utils.ToJakarta(time.Now())
	items := make([]AvailableSlotItem, 0, len(defaultClinicSlotTimes))
	for _, slotStr := range defaultClinicSlotTimes {
		slotStart, err := parseDateTimeJakarta(dateStr, slotStr)
		if err != nil {
			continue
		}
		available := !slotStart.Before(nowJakarta) && IsSlotAvailable(booked, slotStart, duration)
		items = append(items, AvailableSlotItem{
			Time:      slotStr,
			Label:     slotStr + " WIB",
			Available: available,
		})
	}
	return items, nil
}

func (s *service) CreatePublicBooking(orgID string, req PublicBookingRequest) (*PublicBookingTicket, error) {
	req.PatientName = strings.TrimSpace(req.PatientName)
	req.PatientPhone = strings.TrimSpace(req.PatientPhone)
	req.PreferredDate = strings.TrimSpace(req.PreferredDate)
	req.PreferredTime = strings.TrimSpace(req.PreferredTime)
	if req.PatientName == "" || req.PatientPhone == "" || req.ServiceID == "" {
		return nil, ErrInvalidBooking
	}

	scheduledAt, err := parseDateTimeJakarta(req.PreferredDate, req.PreferredTime)
	if err != nil {
		return nil, ErrInvalidBooking
	}
	if scheduledAt.Before(utils.ToJakarta(time.Now())) {
		return nil, ErrSlotUnavailable
	}

	svc, err := s.svcRepo.GetPublicLandingByID(req.ServiceID, orgID)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, ErrNotFound
	}
	duration := svc.DurationMinutes
	if duration <= 0 {
		duration = 60
	}

	var validPromoCode *string
	if req.PromoCode != nil && strings.TrimSpace(*req.PromoCode) != "" {
		code := strings.ToUpper(strings.TrimSpace(*req.PromoCode))
		promo, err := s.promoRepo.FindActiveByCode(orgID, code, utils.ToJakarta(time.Now()))
		if err != nil {
			return nil, err
		}
		if promo == nil {
			return nil, ErrInvalidPromo
		}
		validPromoCode = &promo.PromoCode
	}

	dayStart := time.Date(scheduledAt.Year(), scheduledAt.Month(), scheduledAt.Day(), 0, 0, 0, 0, utils.JakartaLocation)
	dayEnd := dayStart.Add(24 * time.Hour)
	booked, err := s.repo.GetBookedRangesForDate(orgID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	if !IsSlotAvailable(booked, scheduledAt, duration) {
		return nil, ErrSlotUnavailable
	}

	patientID, err := s.repo.FindOrCreatePatientForBooking(orgID, req.PatientName, req.PatientPhone)
	if err != nil {
		return nil, err
	}

	bookingCode := "SBC-" + strings.ToUpper(strings.ReplaceAll(utils.NewUUID(), "-", "")[24:30])
	now := time.Now()
	var quizSubID *string
	if req.QuizSubmissionID != nil && strings.TrimSpace(*req.QuizSubmissionID) != "" {
		trimmed := strings.TrimSpace(*req.QuizSubmissionID)
		quizSubID = &trimmed
	}
	var notesPtr *string
	if req.Notes != nil && strings.TrimSpace(*req.Notes) != "" {
		trimmed := strings.TrimSpace(*req.Notes)
		notesPtr = &trimmed
	}

	appt := models.Appointment{
		ID:               utils.NewUUID(),
		PatientID:        patientID,
		ServiceID:        svc.ID,
		ScheduledAt:      scheduledAt,
		DurationMinutes:  &duration,
		Status:           "scheduled",
		Source:           "online_booking",
		BookingCode:      &bookingCode,
		PromoCode:        validPromoCode,
		QuizSubmissionID: quizSubID,
		Notes:            notesPtr,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.Create(&appt, orgID); err != nil {
		return nil, err
	}

	return &PublicBookingTicket{
		ID:              appt.ID,
		BookingCode:     bookingCode,
		ServiceID:       svc.ID,
		ServiceName:     svc.Name,
		DurationMinutes: duration,
		PreferredDate:   req.PreferredDate,
		PreferredTime:   req.PreferredTime,
		ScheduledAt:     scheduledAt,
		PatientName:     req.PatientName,
		PatientPhone:    req.PatientPhone,
		PromoCode:       validPromoCode,
		Notes:           notesPtr,
		Status:          appt.Status,
	}, nil
}

// IsSlotAvailable returns true when [slotStart, slotStart+durationMin) does not
// overlap any existing non-cancelled booked slot.
func IsSlotAvailable(booked []BookedSlot, slotStart time.Time, durationMin int) bool {
	if durationMin <= 0 {
		durationMin = 60
	}
	slotEnd := slotStart.Add(time.Duration(durationMin) * time.Minute)
	for _, b := range booked {
		bDur := b.DurationMinutes
		if bDur <= 0 {
			bDur = 60
		}
		bEnd := b.Start.Add(time.Duration(bDur) * time.Minute)
		if slotStart.Before(bEnd) && slotEnd.After(b.Start) {
			return false
		}
	}
	return true
}

func parseDateTimeJakarta(dateStr, timeStr string) (time.Time, error) {
	cleanedTime := strings.TrimSpace(strings.TrimSuffix(timeStr, "WIB"))
	cleanedTime = strings.TrimSpace(cleanedTime)
	return time.ParseInLocation("2006-01-02 15:04", dateStr+" "+cleanedTime, utils.JakartaLocation)
}
