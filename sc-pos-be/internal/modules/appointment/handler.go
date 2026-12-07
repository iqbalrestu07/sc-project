package appointment

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/models"
	orgModule "github.com/sc-pos/backend/internal/modules/organization"
	"github.com/sc-pos/backend/internal/utils"
)

type Handler struct {
	service    Service
	orgService orgModule.Service
}

func NewHandler(service Service, orgService orgModule.Service) *Handler {
	return &Handler{service: service, orgService: orgService}
}

func NewModule() *Handler {
	return NewHandler(NewService(NewRepository()), orgModule.NewService(orgModule.NewRepository()))
}

func (h *Handler) PublicServices(c *gin.Context) {
	org, err := orgModule.NewService(orgModule.NewRepository()).ResolvePublicOrganization(c.Query("org"))
	if errors.Is(err, orgModule.ErrOrgNotFound) {
		utils.ErrorResponse(c, http.StatusNotFound, "public organization not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	services, err := h.service.ListPublicServices(org.ID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, services)
}

func (h *Handler) PublicCreate(c *gin.Context) {
	org, err := orgModule.NewService(orgModule.NewRepository()).ResolvePublicOrganization(c.Query("org"))
	if errors.Is(err, orgModule.ErrOrgNotFound) {
		utils.ErrorResponse(c, http.StatusNotFound, "public organization not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	var req PublicQuickBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	req.FullName = strings.TrimSpace(req.FullName)
	req.Phone = strings.TrimSpace(req.Phone)
	if req.FullName == "" || req.Phone == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "nama lengkap dan nomor HP wajib diisi")
		return
	}

	appt, err := h.service.CreatePublicQuickBooking(org.ID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Janji perawatan berhasil dibuat", appt)
}

func (h *Handler) List(c *gin.Context) {
	orgID := c.GetString("org_id")
	appointments, err := h.service.List(orgID, nil, nil)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, appointments)
}

func (h *Handler) Calendar(c *gin.Context) {
	orgID := c.GetString("org_id")
	start, err := parseOptionalTime(c.Query("start_date"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid start_date")
		return
	}
	end, err := parseOptionalTime(c.Query("end_date"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "invalid end_date")
		return
	}
	appointments, err := h.service.List(orgID, start, end)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, appointments)
}

func (h *Handler) AvailableSlots(c *gin.Context) {
	orgID := c.GetString("org_id")
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = utils.ToJakarta(time.Now()).Format("2006-01-02")
	}
	slots, err := h.service.GetAvailableSlots(orgID, dateStr, c.Query("service_id"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, slots)
}

func (h *Handler) resolvePublicOrgID(c *gin.Context) (string, bool) {
	org, err := h.orgService.ResolvePublicOrganization(c.Query("org"))
	if errors.Is(err, orgModule.ErrOrgNotFound) {
		utils.ErrorResponse(c, http.StatusNotFound, "public organization not found")
		return "", false
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return "", false
	}
	return org.ID, true
}

func (h *Handler) PublicLandingOverview(c *gin.Context) {
	orgID, ok := h.resolvePublicOrgID(c)
	if !ok {
		return
	}
	overview, err := h.service.GetPublicLandingOverview(orgID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, overview)
}

func (h *Handler) PublicAvailableSlots(c *gin.Context) {
	orgID, ok := h.resolvePublicOrgID(c)
	if !ok {
		return
	}
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = utils.ToJakarta(time.Now()).Format("2006-01-02")
	}
	slots, err := h.service.GetAvailableSlots(orgID, dateStr, c.Query("service_id"))
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, slots)
}

func (h *Handler) CreatePublicBooking(c *gin.Context) {
	orgID, ok := h.resolvePublicOrgID(c)
	if !ok {
		return
	}
	var req PublicBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	ticket, err := h.service.CreatePublicBooking(orgID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Reservasi berhasil dibuat", ticket)
}

func (h *Handler) Get(c *gin.Context) {
	orgID := c.GetString("org_id")
	appointment, err := h.service.Get(c.Param("id"), orgID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, appointment)
}

func (h *Handler) Create(c *gin.Context) {
	orgID := c.GetString("org_id")
	var req models.Appointment
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	userID := getUserID(c)
	appointment, err := h.service.Create(req, userID, orgID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Appointment created successfully", appointment)
}

func (h *Handler) Update(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.Appointment
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	appointment, err := h.service.Update(c.Param("id"), orgID, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Appointment updated successfully", appointment)
}

func (h *Handler) Delete(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	if err := h.service.Delete(c.Param("id"), orgID, userID); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Appointment deleted successfully", nil)
}

// Cancel handles POST /appointments/:id/cancel
// Cancels an appointment and its linked draft transaction. Available to all
// org members (not admin-only) so cashiers and doctors can cancel walk-ins
// from the queue page. If the linked transaction is already paid, returns 409.
func (h *Handler) Cancel(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	appointment, err := h.service.Cancel(c.Param("id"), orgID, userID)
	if err != nil {
		if errors.Is(err, ErrTransactionPaid) {
			utils.ErrorResponse(c, http.StatusConflict, "Tidak dapat membatalkan: transaksi sudah dibayar")
			return
		}
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Appointment berhasil dibatalkan", appointment)
}

// UpdateStatus handles PATCH /appointments/:id/status
// Used by the queue page to move patients between antrian → dilayani → selesai.
func (h *Handler) UpdateStatus(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")

	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "status is required")
		return
	}

	appointment, err := h.service.UpdateStatus(c.Param("id"), body.Status, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Appointment status updated", appointment)
}

// TodayQueue handles GET /appointments/today
// Returns today's appointments grouped by queue status:
//   - waiting:     scheduled + confirmed (dalam antrian)
//   - in_progress: in_progress (sedang dilayani)
//   - completed:   completed (selesai, siap bayar)
func (h *Handler) TodayQueue(c *gin.Context) {
	orgID := c.GetString("org_id")

	// Get today's range in Jakarta time
	jakarta, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(jakarta)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, jakarta)
	endOfDay := startOfDay.Add(24 * time.Hour)

	appointments, err := h.service.ListAll(orgID, &startOfDay, &endOfDay)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	// Group by status and enrich with all services from linked transaction
	type QueueItem struct {
		AppointmentWithRelations
		AllServices []string `json:"all_services"` // all service names from linked transaction
	}
	type QueueGroup struct {
		Waiting    []QueueItem `json:"waiting"`
		InProgress []QueueItem `json:"in_progress"`
		Completed  []QueueItem `json:"completed"`
		Other      []QueueItem `json:"other"`
	}
	groups := QueueGroup{
		Waiting:    []QueueItem{},
		InProgress: []QueueItem{},
		Completed:  []QueueItem{},
		Other:      []QueueItem{},
	}
	apptIDs := make([]string, len(appointments))
	for i, a := range appointments {
		apptIDs[i] = a.ID
	}
	servicesByAppt, _ := h.service.GetServicesByAppointments(apptIDs)

	for _, a := range appointments {
		svcNames := servicesByAppt[a.ID]
		if svcNames == nil {
			svcNames = []string{}
		}
		item := QueueItem{
			AppointmentWithRelations: a,
			AllServices:              svcNames,
		}
		// If no transaction services found, fall back to appointment's own service
		if len(item.AllServices) == 0 && a.Service != nil {
			item.AllServices = []string{a.Service.Name}
		}

		switch a.Status {
		case "scheduled", "confirmed":
			groups.Waiting = append(groups.Waiting, item)
		case "in_progress":
			groups.InProgress = append(groups.InProgress, item)
		case "completed":
			groups.Completed = append(groups.Completed, item)
		default:
			groups.Other = append(groups.Other, item)
		}
	}

	utils.SuccessResponse(c, http.StatusOK, groups)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInvalidBooking), errors.Is(err, ErrInvalidPromo):
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrSlotUnavailable):
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
	default:
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	// Convert the absolute instant to Asia/Jakarta wall-clock so the query
	// boundaries match the TIMESTAMP (without time zone) values stored in the DB.
	jakarta := utils.ToJakarta(parsed)
	return &jakarta, nil
}

func getUserID(c *gin.Context) *string {
	value, ok := c.Get("user_id")
	if !ok {
		return nil
	}
	userID, ok := value.(string)
	if !ok || userID == "" {
		return nil
	}
	return &userID
}
