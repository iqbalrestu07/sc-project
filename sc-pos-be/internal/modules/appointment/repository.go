package appointment

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/sc-pos/backend/internal/database"
	"github.com/sc-pos/backend/internal/models"
	"github.com/sc-pos/backend/internal/utils"
)

type Repository struct {
	db *sql.DB
}

type AppointmentWithRelations struct {
	models.Appointment
	Patient   *PatientSummary `json:"patient,omitempty"`
	Service   *ServiceSummary `json:"service,omitempty"`
	Doctor    *StaffSummary   `json:"doctor,omitempty"`
	Therapist *StaffSummary   `json:"therapist,omitempty"`
}

type PatientSummary struct {
	ID          string  `json:"id"`
	FullName    string  `json:"full_name"`
	PatientCode string  `json:"patient_code"`
	Phone       *string `json:"phone,omitempty"`
	WhatsApp    *string `json:"whatsapp,omitempty"`
}

type ServiceSummary struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	BasePrice       float64 `json:"base_price"`
	DurationMinutes *int    `json:"duration_minutes,omitempty"`
}

type StaffSummary struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
}

type PublicServiceSummary struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	BasePrice       float64 `json:"base_price"`
	DurationMinutes *int    `json:"duration_minutes,omitempty"`
}

type PublicQuickBookingRequest struct {
	FullName      string `json:"full_name" binding:"required"`
	Phone         string `json:"phone" binding:"required"`
	ServiceID     string `json:"service_id" binding:"required"`
	ScheduledDate string `json:"scheduled_date" binding:"required"`
	ScheduledTime string `json:"scheduled_time" binding:"required"`
	Notes         string `json:"notes"`
}

func (r *Repository) ListPublicServices(orgID string) ([]PublicServiceSummary, error) {
	rows, err := r.db.Query(`
		SELECT id, name, base_price, duration_minutes
		FROM services
		WHERE organization_id = $1
		  AND deleted_at IS NULL
		  AND COALESCE(is_active, true) = true
		ORDER BY name ASC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to list public services: %w", err)
	}
	defer rows.Close()

	var list []PublicServiceSummary
	for rows.Next() {
		var s PublicServiceSummary
		if err := rows.Scan(&s.ID, &s.Name, &s.BasePrice, &s.DurationMinutes); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	if list == nil {
		list = []PublicServiceSummary{}
	}
	return list, rows.Err()
}

func (r *Repository) CreatePublicQuickBooking(orgID string, req PublicQuickBookingRequest) (*AppointmentWithRelations, error) {
	scheduledAt, err := time.ParseInLocation("2006-01-02 15:04", req.ScheduledDate+" "+req.ScheduledTime, utils.JakartaLocation)
	if err != nil {
		return nil, fmt.Errorf("format tanggal atau jam tidak valid (YYYY-MM-DD & HH:MM)")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin booking transaction: %w", err)
	}
	defer tx.Rollback()

	var duration int
	err = tx.QueryRow(`
		SELECT COALESCE(duration_minutes, 30)
		FROM services
		WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL
	`, req.ServiceID, orgID).Scan(&duration)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("layanan tidak ditemukan")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to verify service: %w", err)
	}

	var patientID string
	err = tx.QueryRow(`
		SELECT id FROM patients
		WHERE organization_id = $1
		  AND deleted_at IS NULL
		  AND (phone = $2 OR whatsapp = $2)
		ORDER BY created_at ASC
		LIMIT 1
	`, orgID, req.Phone).Scan(&patientID)

	if err == sql.ErrNoRows {
		patientID = utils.NewUUID()
		patientCode := "PAT-" + strings.ToUpper(utils.NewUUID()[:8])
		now := time.Now()
		if _, err := tx.Exec(`
			INSERT INTO patients (
				id, patient_code, full_name, phone, whatsapp, is_active,
				reminder_opt_in, organization_id, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $4, true, true, $5, $6, $6)
		`, patientID, patientCode, req.FullName, req.Phone, orgID, now); err != nil {
			return nil, fmt.Errorf("failed to create patient: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to lookup patient: %w", err)
	}

	apptID := utils.NewUUID()
	now := time.Now()
	noteText := "[Booking Online]"
	if trimmed := strings.TrimSpace(req.Notes); trimmed != "" {
		noteText = "[Booking Online] " + trimmed
	}

	if _, err := tx.Exec(`
		INSERT INTO appointments (
			id, patient_id, service_id, scheduled_at, duration_minutes,
			status, source, notes, organization_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, 'scheduled', 'appointment', $6, $7, $8, $8)
	`, apptID, patientID, req.ServiceID, scheduledAt, duration, noteText, orgID, now); err != nil {
		return nil, fmt.Errorf("failed to create appointment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit booking: %w", err)
	}
	return r.Get(apptID, orgID)
}

func NewRepository() *Repository {
	return &Repository{db: database.DB}
}

// GetServicesByAppointments batch-loads all service names per appointment ID
// in a single query, avoiding N+1 round trips in TodayQueue.
func (r *Repository) GetServicesByAppointments(appointmentIDs []string) (map[string][]string, error) {
	result := make(map[string][]string)
	if len(appointmentIDs) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(`
		SELECT t.appointment_id, svc.name
		FROM transaction_items ti
		JOIN transactions t ON t.id = ti.transaction_id
		JOIN services svc ON svc.id = ti.service_id
		WHERE t.appointment_id = ANY($1::uuid[])
		  AND ti.service_id IS NOT NULL
		  AND ti.deleted_at IS NULL
		  AND t.deleted_at IS NULL
		ORDER BY svc.name
	`, pq.Array(appointmentIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var apptID, name string
		if err := rows.Scan(&apptID, &name); err != nil {
			return nil, err
		}
		result[apptID] = append(result[apptID], name)
	}
	return result, rows.Err()
}

// GetServicesByAppointment returns all service names from the transaction
// linked to an appointment. Used by the queue page to show all selected
// services (not just the first one stored in appointments.service_id).
func (r *Repository) GetServicesByAppointment(appointmentID string) ([]string, error) {
	rows, err := r.db.Query(`
		SELECT svc.name
		FROM transaction_items ti
		JOIN transactions t ON t.id = ti.transaction_id
		JOIN services svc ON svc.id = ti.service_id
		WHERE t.appointment_id = $1
		  AND ti.service_id IS NOT NULL
		  AND ti.deleted_at IS NULL
		  AND t.deleted_at IS NULL
		ORDER BY svc.name
	`, appointmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if names == nil {
		names = []string{}
	}
	return names, nil
}

func (r *Repository) List(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error) {
	query := `
		SELECT a.id, a.patient_id, a.service_id, a.doctor_id, a.therapist_id,
		       a.scheduled_at, a.duration_minutes, a.status, a.source,
		       a.booking_code, a.promo_code, a.quiz_submission_id,
		       a.notes, a.created_by,
		       a.created_at, a.updated_at,
		       p.id, p.full_name, p.patient_code, p.phone, p.whatsapp,
		       s.id, s.name, s.base_price, s.duration_minutes,
		       d.id, d.full_name,
		       t.id, t.full_name
		FROM appointments a
		LEFT JOIN patients p ON p.id = a.patient_id
		LEFT JOIN services s ON s.id = a.service_id
		LEFT JOIN staff d ON d.id = a.doctor_id
		LEFT JOIN staff t ON t.id = a.therapist_id
		WHERE ($2::timestamp IS NULL OR a.scheduled_at >= $2)
		  AND ($3::timestamp IS NULL OR a.scheduled_at <= $3)
		  AND (a.organization_id = $1 OR ($1::text = '' AND a.organization_id IS NULL))
		  AND a.deleted_at IS NULL
		  AND (a.source IN ('appointment', 'online_booking') OR a.source IS NULL)
		ORDER BY a.scheduled_at ASC
	`
	rows, err := r.db.Query(query, orgID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query appointments: %w", err)
	}
	defer rows.Close()

	var appointments []AppointmentWithRelations
	for rows.Next() {
		appointment, err := scanAppointmentWithRelations(rows)
		if err != nil {
			return nil, err
		}
		appointments = append(appointments, appointment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read appointments: %w", err)
	}
	if appointments == nil {
		appointments = []AppointmentWithRelations{}
	}
	return appointments, nil
}

// ListAll returns appointments within the given time range regardless of source
// (includes both regular appointments and walk-ins). Used by the today queue,
// which should show every visit scheduled for today. The calendar view uses
// List instead, which excludes walk-ins.
func (r *Repository) ListAll(orgID string, start, end *time.Time) ([]AppointmentWithRelations, error) {
	query := `
		SELECT a.id, a.patient_id, a.service_id, a.doctor_id, a.therapist_id,
		       a.scheduled_at, a.duration_minutes, a.status, a.source,
		       a.booking_code, a.promo_code, a.quiz_submission_id,
		       a.notes, a.created_by,
		       a.created_at, a.updated_at,
		       p.id, p.full_name, p.patient_code, p.phone, p.whatsapp,
		       s.id, s.name, s.base_price, s.duration_minutes,
		       d.id, d.full_name,
		       t.id, t.full_name
		FROM appointments a
		LEFT JOIN patients p ON p.id = a.patient_id
		LEFT JOIN services s ON s.id = a.service_id
		LEFT JOIN staff d ON d.id = a.doctor_id
		LEFT JOIN staff t ON t.id = a.therapist_id
		WHERE ($2::timestamp IS NULL OR a.scheduled_at >= $2)
		  AND ($3::timestamp IS NULL OR a.scheduled_at <= $3)
		  AND (a.organization_id = $1 OR ($1::text = '' AND a.organization_id IS NULL))
		  AND a.deleted_at IS NULL
		ORDER BY a.scheduled_at ASC
	`
	rows, err := r.db.Query(query, orgID, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query appointments: %w", err)
	}
	defer rows.Close()

	var appointments []AppointmentWithRelations
	for rows.Next() {
		appointment, err := scanAppointmentWithRelations(rows)
		if err != nil {
			return nil, err
		}
		appointments = append(appointments, appointment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read appointments: %w", err)
	}
	if appointments == nil {
		appointments = []AppointmentWithRelations{}
	}
	return appointments, nil
}

func (r *Repository) Get(id, orgID string) (*AppointmentWithRelations, error) {
	row := r.db.QueryRow(`
		SELECT a.id, a.patient_id, a.service_id, a.doctor_id, a.therapist_id,
		       a.scheduled_at, a.duration_minutes, a.status, a.source,
		       a.booking_code, a.promo_code, a.quiz_submission_id,
		       a.notes, a.created_by,
		       a.created_at, a.updated_at,
		       p.id, p.full_name, p.patient_code, p.phone, p.whatsapp,
		       s.id, s.name, s.base_price, s.duration_minutes,
		       d.id, d.full_name,
		       t.id, t.full_name
		FROM appointments a
		LEFT JOIN patients p ON p.id = a.patient_id
		LEFT JOIN services s ON s.id = a.service_id
		LEFT JOIN staff d ON d.id = a.doctor_id
		LEFT JOIN staff t ON t.id = a.therapist_id
		WHERE a.id = $1
		  AND (a.organization_id = $2 OR ($2::text = '' AND a.organization_id IS NULL))
		  AND a.deleted_at IS NULL
	`, id, orgID)
	appointment, err := scanAppointmentWithRelations(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &appointment, nil
}

func (r *Repository) Create(appointment *models.Appointment, orgID string) error {
	var orgVal interface{}
	if orgID != "" {
		orgVal = orgID
	}
	_, err := r.db.Exec(`
		INSERT INTO appointments (
			id, patient_id, service_id, doctor_id, therapist_id, scheduled_at,
			duration_minutes, status, source, booking_code, promo_code, quiz_submission_id,
			notes, created_by, organization_id, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, appointment.ID, appointment.PatientID, appointment.ServiceID, appointment.DoctorID,
		appointment.TherapistID, appointment.ScheduledAt, appointment.DurationMinutes,
		appointment.Status, appointment.Source, appointment.BookingCode, appointment.PromoCode,
		appointment.QuizSubmissionID, appointment.Notes, appointment.CreatedBy, orgVal,
		appointment.CreatedAt, appointment.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create appointment: %w", err)
	}
	return nil
}

func (r *Repository) Update(id string, appointment *models.Appointment, orgID string) error {
	var updatedByVal interface{}
	if appointment.UpdatedBy != nil {
		updatedByVal = *appointment.UpdatedBy
	}
	var orgVal interface{}
	if orgID != "" {
		orgVal = orgID
	}
	result, err := r.db.Exec(`
		UPDATE appointments
		SET patient_id = COALESCE(NULLIF($1, ''), patient_id),
		    service_id = COALESCE(NULLIF($2, ''), service_id),
		    doctor_id = $3,
		    therapist_id = $4,
		    scheduled_at = COALESCE($5, scheduled_at),
		    duration_minutes = $6,
		    status = COALESCE(NULLIF($7, ''), status),
		    notes = $8,
		    updated_by = $9,
		    updated_at = NOW()
		WHERE id = $10
		  AND (organization_id = $11 OR ($11::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
	`, appointment.PatientID, appointment.ServiceID, appointment.DoctorID,
		appointment.TherapistID, appointment.ScheduledAt, appointment.DurationMinutes,
		appointment.Status, appointment.Notes, updatedByVal, id, orgVal)
	if err != nil {
		return fmt.Errorf("failed to update appointment: %w", err)
	}
	return checkRows(result)
}

func (r *Repository) Delete(id, orgID, userByID string) error {
	var userVal interface{}
	if userByID != "" {
		userVal = userByID
	}
	var orgVal interface{}
	if orgID != "" {
		orgVal = orgID
	}
	result, err := r.db.Exec(`
		UPDATE appointments
		SET deleted_at = NOW(), status = 'cancelled', updated_by = $3
		WHERE id = $1
		  AND (organization_id = $2 OR ($2::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL`,
		id, orgVal, userVal)
	if err != nil {
		return fmt.Errorf("failed to delete appointment: %w", err)
	}
	return checkRows(result)
}

// UpdateStatus updates only the status of an appointment.
// This is used by the queue page to move patients between states
// (scheduled → in_progress → completed) without sending the full appointment body.
func (r *Repository) UpdateStatus(id, status, orgID, userID string) error {
	var orgVal interface{}
	if orgID != "" {
		orgVal = orgID
	}
	var userVal interface{}
	if userID != "" {
		userVal = userID
	}
	result, err := r.db.Exec(`
		UPDATE appointments
		SET status = $3, updated_by = $4, updated_at = NOW()
		WHERE id = $1
		  AND (organization_id = $2 OR ($2::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
	`, id, orgVal, status, userVal)
	if err != nil {
		return fmt.Errorf("failed to update appointment status: %w", err)
	}
	return checkRows(result)
}

type appointmentScanner interface {
	Scan(dest ...interface{}) error
}

func scanAppointmentWithRelations(scanner appointmentScanner) (AppointmentWithRelations, error) {
	var result AppointmentWithRelations
	var patientID, patientName, patientCode sql.NullString
	var patientPhone, patientWhatsApp sql.NullString
	var serviceID, serviceName sql.NullString
	var servicePrice sql.NullFloat64
	var serviceDuration sql.NullInt64
	var doctorID, doctorName sql.NullString
	var therapistID, therapistName sql.NullString
	var bookingCode, promoCode, quizSubID sql.NullString

	err := scanner.Scan(
		&result.ID, &result.PatientID, &result.ServiceID, &result.DoctorID,
		&result.TherapistID, &result.ScheduledAt, &result.DurationMinutes,
		&result.Status, &result.Source, &bookingCode, &promoCode, &quizSubID,
		&result.Notes, &result.CreatedBy, &result.CreatedAt,
		&result.UpdatedAt, &patientID, &patientName, &patientCode, &patientPhone,
		&patientWhatsApp, &serviceID, &serviceName, &servicePrice, &serviceDuration,
		&doctorID, &doctorName, &therapistID, &therapistName,
	)
	if err != nil {
		return AppointmentWithRelations{}, err
	}
	if bookingCode.Valid {
		result.BookingCode = &bookingCode.String
	}
	if promoCode.Valid {
		result.PromoCode = &promoCode.String
	}
	if quizSubID.Valid {
		result.QuizSubmissionID = &quizSubID.String
	}

	if patientID.Valid {
		result.Patient = &PatientSummary{ID: patientID.String, FullName: patientName.String, PatientCode: patientCode.String}
		if patientPhone.Valid {
			result.Patient.Phone = &patientPhone.String
		}
		if patientWhatsApp.Valid {
			result.Patient.WhatsApp = &patientWhatsApp.String
		}
	}
	if serviceID.Valid {
		result.Service = &ServiceSummary{ID: serviceID.String, Name: serviceName.String, BasePrice: servicePrice.Float64}
		if serviceDuration.Valid {
			duration := int(serviceDuration.Int64)
			result.Service.DurationMinutes = &duration
		}
	}
	if doctorID.Valid {
		result.Doctor = &StaffSummary{ID: doctorID.String, FullName: doctorName.String}
	}
	if therapistID.Valid {
		result.Therapist = &StaffSummary{ID: therapistID.String, FullName: therapistName.String}
	}

	// The DB column is TIMESTAMP (without time zone). The driver returns the
	// stored wall-clock value in UTC, so we must reinterpret those digits as
	// Asia/Jakarta (WIB) before returning them to the frontend.
	result.ScheduledAt = utils.JakartaWallClock(result.ScheduledAt)

	return result, nil
}

func checkRows(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// BookedSlot represents an occupied time range on a specific day.
type BookedSlot struct {
	Start           time.Time
	DurationMinutes int
}

// GetBookedRangesForDate returns active non-cancelled appointments on a given date window.
func (r *Repository) GetBookedRangesForDate(orgID string, dayStart, dayEnd time.Time) ([]BookedSlot, error) {
	rows, err := r.db.Query(`
		SELECT a.scheduled_at, COALESCE(a.duration_minutes, s.duration_minutes, 60)
		FROM appointments a
		LEFT JOIN services s ON s.id = a.service_id
		WHERE (a.organization_id = $1 OR ($1::text = '' AND a.organization_id IS NULL))
		  AND a.deleted_at IS NULL
		  AND a.status NOT IN ('cancelled', 'no_show')
		  AND a.scheduled_at >= $2
		  AND a.scheduled_at < $3
	`, orgID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("failed to query booked ranges: %w", err)
	}
	defer rows.Close()

	var slots []BookedSlot
	for rows.Next() {
		var bs BookedSlot
		if err := rows.Scan(&bs.Start, &bs.DurationMinutes); err != nil {
			return nil, err
		}
		bs.Start = utils.JakartaWallClock(bs.Start)
		if bs.DurationMinutes <= 0 {
			bs.DurationMinutes = 60
		}
		slots = append(slots, bs)
	}
	return slots, rows.Err()
}

// FindOrCreatePatientForBooking looks up an active patient by phone/whatsapp in the org,
// or creates a minimal patient record when a new client books online.
func (r *Repository) FindOrCreatePatientForBooking(orgID, fullName, phone string) (string, error) {
	digits := digitsOnly(phone)
	candidates := phoneCandidates(digits)

	var existingID string
	if len(candidates) > 0 {
		err := r.db.QueryRow(`
			SELECT id
			FROM patients
			WHERE (organization_id = $1 OR ($1::text = '' AND organization_id IS NULL))
			  AND deleted_at IS NULL
			  AND COALESCE(is_active, true) = true
			  AND (
			      REGEXP_REPLACE(COALESCE(phone, ''), '[^0-9]', '', 'g') = ANY($2)
			      OR REGEXP_REPLACE(COALESCE(whatsapp, ''), '[^0-9]', '', 'g') = ANY($2)
			  )
			ORDER BY created_at ASC
			LIMIT 1
		`, orgID, pq.Array(candidates)).Scan(&existingID)
		if err == nil && existingID != "" {
			return existingID, nil
		}
		if err != nil && err != sql.ErrNoRows {
			return "", fmt.Errorf("failed to lookup patient by phone: %w", err)
		}
	}

	patientID := utils.NewUUID()
	patientCode := "PAT-" + strings.ToUpper(strings.ReplaceAll(utils.NewUUID(), "-", "")[24:32])
	waPhone := toWhatsAppDigits(digits)
	now := time.Now()
	var orgVal interface{}
	if orgID != "" {
		orgVal = orgID
	}

	_, err := r.db.Exec(`
		INSERT INTO patients (
			id, patient_code, full_name, phone, whatsapp, tags,
			is_active, reminder_opt_in, organization_id, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, true, true, $7, $8, $9)
	`, patientID, patientCode, strings.TrimSpace(fullName), strings.TrimSpace(phone),
		waPhone, pq.Array([]string{"online_booking"}), orgVal, now, now)
	if err != nil {
		return "", fmt.Errorf("failed to create patient for online booking: %w", err)
	}
	return patientID, nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func phoneCandidates(digits string) []string {
	if digits == "" {
		return nil
	}
	set := map[string]bool{digits: true}
	if strings.HasPrefix(digits, "0") && len(digits) > 1 {
		set["62"+digits[1:]] = true
	} else if strings.HasPrefix(digits, "62") && len(digits) > 2 {
		set["0"+digits[2:]] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	return out
}

func toWhatsAppDigits(digits string) string {
	if strings.HasPrefix(digits, "0") && len(digits) > 1 {
		return "62" + digits[1:]
	}
	return digits
}
