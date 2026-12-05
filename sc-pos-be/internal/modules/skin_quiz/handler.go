package skin_quiz

import (
	"errors"
	"net/http"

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

func (h *Handler) GetPublicConfig(c *gin.Context) {
	orgID, ok := h.resolvePublicOrgID(c)
	if !ok {
		return
	}
	questions, err := h.service.GetPublicConfig(orgID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, questions)
}

func (h *Handler) Evaluate(c *gin.Context) {
	orgID, ok := h.resolvePublicOrgID(c)
	if !ok {
		return
	}
	var req struct {
		SessionToken *string  `json:"session_token"`
		SelectedTags []string `json:"selected_tags" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.Evaluate(orgID, req.SessionToken, req.SelectedTags)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponse(c, http.StatusOK, res)
}

func (h *Handler) ListScenarios(c *gin.Context) {
	orgID := c.GetString("org_id")
	items, err := h.service.ListScenarios(orgID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *Handler) CreateScenario(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizScenario
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.service.CreateScenario(req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Scenario created", created)
}

func (h *Handler) UpdateScenario(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizScenario
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateScenario(c.Param("id"), req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Scenario updated", updated)
}

func (h *Handler) SetScenarioActive(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.SetScenarioActive(c.Param("id"), orgID, userID, req.IsActive); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Scenario status updated", nil)
}

func (h *Handler) DeleteScenario(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	if err := h.service.DeleteScenario(c.Param("id"), orgID, userID); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Scenario deleted", nil)
}

func (h *Handler) GenerateScenarioFromServices(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req struct {
		Mode        string `json:"mode"`
		Name        string `json:"name"`
		Description string `json:"description"`
		IsActive    bool   `json:"is_active"`
	}
	_ = c.ShouldBindJSON(&req)
	created, err := h.service.GenerateScenarioFromServices(req.Mode, req.Name, req.Description, req.IsActive, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Scenarios generated from clinic services", created)
}

func (h *Handler) ListQuestions(c *gin.Context) {
	orgID := c.GetString("org_id")
	items, err := h.service.ListQuestions(orgID, c.Query("scenario_id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *Handler) CreateQuestion(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizQuestion
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.service.CreateQuestion(req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Question created", created)
}

func (h *Handler) UpdateQuestion(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizQuestion
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateQuestion(c.Param("id"), req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Question updated", updated)
}

func (h *Handler) DeleteQuestion(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	if err := h.service.DeleteQuestion(c.Param("id"), orgID, userID); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Question deleted", nil)
}

func (h *Handler) CreateOption(c *gin.Context) {
	orgID := c.GetString("org_id")
	var req models.QuizOption
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.service.CreateOption(req, orgID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Option created", created)
}

func (h *Handler) UpdateOption(c *gin.Context) {
	orgID := c.GetString("org_id")
	var req models.QuizOption
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateOption(c.Param("id"), req, orgID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Option updated", updated)
}

func (h *Handler) DeleteOption(c *gin.Context) {
	orgID := c.GetString("org_id")
	if err := h.service.DeleteOption(c.Param("id"), orgID); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Option deleted", nil)
}

func (h *Handler) ListRules(c *gin.Context) {
	orgID := c.GetString("org_id")
	items, err := h.service.ListRules(orgID, c.Query("scenario_id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, items)
}

func (h *Handler) CreateRule(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizRecommendationRule
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.service.CreateRule(req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusCreated, "Rule created", created)
}

func (h *Handler) UpdateRule(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	var req models.QuizRecommendationRule
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.service.UpdateRule(c.Param("id"), req, orgID, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Rule updated", updated)
}

func (h *Handler) DeleteRule(c *gin.Context) {
	orgID := c.GetString("org_id")
	userID := c.GetString("user_id")
	if err := h.service.DeleteRule(c.Param("id"), orgID, userID); err != nil {
		h.handleError(c, err)
		return
	}
	utils.SuccessResponseWithMessage(c, http.StatusOK, "Rule deleted", nil)
}

func (h *Handler) GetAnalytics(c *gin.Context) {
	orgID := c.GetString("org_id")
	stats, err := h.service.GetAnalytics(orgID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, stats)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrInvalidInput):
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNoRules):
		utils.ErrorResponse(c, http.StatusNotFound, err.Error())
	default:
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
	}
}
