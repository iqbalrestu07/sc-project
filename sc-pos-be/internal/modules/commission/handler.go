package commission

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sc-pos/backend/internal/utils"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func NewModule() *Handler {
	return NewHandler(NewService(NewRepository()))
}

func (h *Handler) List(c *gin.Context) {
	orgID := c.GetString("org_id")
	roleStr := c.GetString("org_role")
	if roleStr == "" {
		roleStr = c.GetString("role")
	}
	idStr := c.GetString("user_id")

	if roleStr == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "invalid role in token")
		return
	}
	if idStr == "" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "invalid user id in token")
		return
	}

	if roleStr != "admin" && roleStr != "doctor" && roleStr != "therapist" {
		utils.ErrorResponse(c, http.StatusForbidden, "insufficient permissions")
		return
	}

	from, to, err := utils.ParseMonthlyDateRange(c.Query("from"), c.Query("to"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	commissions, err := h.service.List(orgID, roleStr, idStr, from.UTC(), to.UTC())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, commissions)
}

func (h *Handler) ListByStaff(c *gin.Context) {
	orgID := c.GetString("org_id")
	from, to, err := utils.ParseMonthlyDateRange(c.Query("from"), c.Query("to"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	commissions, err := h.service.ListByStaff(orgID, c.Param("staffId"), from.UTC(), to.UTC())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, commissions)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	userID := c.GetString("user_id")
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateStatus(req.IDs, req.Status, userID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Commission status updated", nil)
}
