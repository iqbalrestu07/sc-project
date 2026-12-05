package skin_quiz

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/sc-pos/backend/internal/cache"
	"github.com/sc-pos/backend/internal/models"
	"github.com/sc-pos/backend/internal/utils"
)

var (
	ErrNotFound     = errors.New("quiz item not found")
	ErrInvalidInput = errors.New("invalid quiz data")
	ErrNoRules      = errors.New("no active skin quiz recommendation rules configured")
)

const quizConfigTTL = 5 * time.Minute

type EvaluationResult struct {
	SubmissionID       string                       `json:"submission_id"`
	MatchedRuleID      string                       `json:"matched_rule_id"`
	CustomHeadline     string                       `json:"custom_headline"`
	CustomReason       string                       `json:"custom_reason"`
	PromoCode          *string                      `json:"promo_code,omitempty"`
	RecommendedService *models.PublicLandingService `json:"recommended_service"`
}

type Service interface {
	GetPublicConfig(orgID string) ([]models.QuizQuestion, error)
	Evaluate(orgID string, sessionToken *string, selectedTags []string) (*EvaluationResult, error)
	ListScenarios(orgID string) ([]models.QuizScenario, error)
	CreateScenario(req models.QuizScenario, orgID, userID string) (*models.QuizScenario, error)
	UpdateScenario(id string, req models.QuizScenario, orgID, userID string) (*models.QuizScenario, error)
	SetScenarioActive(id, orgID, userID string, active bool) error
	DeleteScenario(id, orgID, userID string) error
	GenerateScenarioFromServices(mode, name, description string, activate bool, orgID, userID string) ([]models.QuizScenario, error)
	ListQuestions(orgID, scenarioID string) ([]models.QuizQuestion, error)
	CreateQuestion(req models.QuizQuestion, orgID, userID string) (*models.QuizQuestion, error)
	UpdateQuestion(id string, req models.QuizQuestion, orgID, userID string) (*models.QuizQuestion, error)
	DeleteQuestion(id, orgID, userID string) error
	CreateOption(req models.QuizOption, orgID string) (*models.QuizOption, error)
	UpdateOption(id string, req models.QuizOption, orgID string) (*models.QuizOption, error)
	DeleteOption(id, orgID string) error
	ListRules(orgID, scenarioID string) ([]models.QuizRecommendationRule, error)
	CreateRule(req models.QuizRecommendationRule, orgID, userID string) (*models.QuizRecommendationRule, error)
	UpdateRule(id string, req models.QuizRecommendationRule, orgID, userID string) (*models.QuizRecommendationRule, error)
	DeleteRule(id, orgID, userID string) error
	GetAnalytics(orgID string) (*models.QuizAnalytics, error)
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

func (s *service) GetPublicConfig(orgID string) ([]models.QuizQuestion, error) {
	cacheKey := "quiz:" + orgID + ":config"
	if cached, ok := cache.Default().Get(cacheKey); ok {
		if qs, ok := cached.([]models.QuizQuestion); ok {
			return qs, nil
		}
	}
	qs, err := s.repo.ListQuestions(orgID, true, "")
	if err != nil {
		return nil, err
	}
	cache.Default().Set(cacheKey, qs, quizConfigTTL)
	return qs, nil
}

func (s *service) Evaluate(orgID string, sessionToken *string, selectedTags []string) (*EvaluationResult, error) {
	rules, err := s.repo.ListRules(orgID, true, "")
	if err != nil {
		return nil, err
	}
	matched := MatchBestRule(rules, selectedTags)
	if matched == nil {
		return nil, ErrNoRules
	}

	activeScenarioID, _ := s.repo.GetActiveScenarioID(orgID)
	now := time.Now()
	sub := models.QuizSubmission{
		ID:                   utils.NewUUID(),
		ScenarioID:           activeScenarioID,
		SessionToken:         sessionToken,
		SelectedTags:         normalizeTags(selectedTags),
		MatchedRuleID:        &matched.ID,
		RecommendedServiceID: &matched.RecommendedServiceID,
		OrganizationID:       orgID,
		CreatedAt:            now,
	}
	if err := s.repo.CreateSubmission(&sub, orgID); err != nil {
		return nil, err
	}

	return &EvaluationResult{
		SubmissionID:       sub.ID,
		MatchedRuleID:      matched.ID,
		CustomHeadline:     matched.CustomHeadline,
		CustomReason:       matched.CustomReason,
		PromoCode:          matched.PromoCode,
		RecommendedService: matched.Service,
	}, nil
}

// MatchBestRule selects the rule with the highest intersection count against
// selectedTags, breaking ties by lowest priority. Falls back to is_fallback=true.
func MatchBestRule(rules []models.QuizRecommendationRule, selectedTags []string) *models.QuizRecommendationRule {
	if len(rules) == 0 {
		return nil
	}
	tagSet := make(map[string]struct{}, len(selectedTags))
	for _, t := range selectedTags {
		norm := strings.ToUpper(strings.TrimSpace(t))
		if norm != "" {
			tagSet[norm] = struct{}{}
		}
	}

	hasSelectedConcern := false
	for tag := range tagSet {
		if strings.HasPrefix(tag, "CONCERN_") {
			hasSelectedConcern = true
			break
		}
	}

	var bestRule *models.QuizRecommendationRule
	bestMatches := 0
	var fallbackRule *models.QuizRecommendationRule

	for i := range rules {
		r := &rules[i]
		if !r.IsActive {
			continue
		}
		if r.IsFallback && fallbackRule == nil {
			fallbackRule = r
		}

		// Prevent secondary tags (e.g. SKIN_SENSITIVE, PREF_RELAX) from matching
		// a rule whose primary CONCERN_* tag contradicts the user's Step 1 choice.
		if hasSelectedConcern {
			ruleHasConcern := false
			concernMatched := false
			for _, reqTag := range r.RequiredTags {
				norm := strings.ToUpper(strings.TrimSpace(reqTag))
				if strings.HasPrefix(norm, "CONCERN_") {
					ruleHasConcern = true
					if _, ok := tagSet[norm]; ok {
						concernMatched = true
						break
					}
				}
			}
			if ruleHasConcern && !concernMatched {
				continue
			}
		}

		matches := 0
		for _, reqTag := range r.RequiredTags {
			if _, ok := tagSet[strings.ToUpper(strings.TrimSpace(reqTag))]; ok {
				matches++
			}
		}
		if matches == 0 {
			continue
		}
		if bestRule == nil || matches > bestMatches || (matches == bestMatches && r.Priority < bestRule.Priority) {
			bestRule = r
			bestMatches = matches
		}
	}

	if bestRule != nil {
		return bestRule
	}
	if fallbackRule != nil {
		return fallbackRule
	}
	return &rules[0]
}

func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		trimmed := strings.TrimSpace(t)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func (s *service) ListScenarios(orgID string) ([]models.QuizScenario, error) {
	return s.repo.ListScenarios(orgID)
}

func (s *service) CreateScenario(req models.QuizScenario, orgID, userID string) (*models.QuizScenario, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidInput
	}
	now := time.Now()
	req.ID = utils.NewUUID()
	req.OrganizationID = orgID
	req.CreatedAt = now
	req.UpdatedAt = now
	if userID != "" {
		req.CreatedBy = &userID
	}
	if err := s.repo.CreateScenario(&req, orgID); err != nil {
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return &req, nil
}

func (s *service) UpdateScenario(id string, req models.QuizScenario, orgID, userID string) (*models.QuizScenario, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidInput
	}
	if userID != "" {
		req.UpdatedBy = &userID
	}
	if err := s.repo.UpdateScenario(id, &req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	req.ID = id
	return &req, nil
}

func (s *service) SetScenarioActive(id, orgID, userID string, active bool) error {
	if err := s.repo.SetScenarioActive(id, orgID, userID, active); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return nil
}

func (s *service) DeleteScenario(id, orgID, userID string) error {
	if err := s.repo.DeleteScenario(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return nil
}

func (s *service) persistGeneratedPlan(plan utils.GeneratedQuizPlan, activate bool, promoPtr *string, orgID, userID string) (*models.QuizScenario, error) {
	desc := plan.ScenarioDescription
	sc, err := s.CreateScenario(models.QuizScenario{
		Name:        plan.ScenarioName,
		Description: &desc,
		IsActive:    activate,
	}, orgID, userID)
	if err != nil {
		return nil, err
	}

	scID := sc.ID
	for _, q := range plan.Questions {
		sub := q.Subtitle
		createdQ, err := s.CreateQuestion(models.QuizQuestion{
			ScenarioID:   &scID,
			StepOrder:    q.StepOrder,
			QuestionText: q.QuestionText,
			Subtitle:     &sub,
			IsActive:     true,
		}, orgID, userID)
		if err != nil {
			return nil, err
		}
		for _, opt := range q.Options {
			optDesc := opt.Description
			if _, err := s.CreateOption(models.QuizOption{
				QuestionID:  createdQ.ID,
				Label:       opt.Label,
				Description: &optDesc,
				TagKey:      opt.TagKey,
				SortOrder:   opt.SortOrder,
			}, orgID); err != nil {
				return nil, err
			}
		}
	}

	for _, rule := range plan.Rules {
		if _, err := s.CreateRule(models.QuizRecommendationRule{
			ScenarioID:           &scID,
			Name:                 rule.Name,
			Priority:             rule.Priority,
			RequiredTags:         rule.RequiredTags,
			RecommendedServiceID: rule.RecommendedServiceID,
			CustomHeadline:       rule.CustomHeadline,
			CustomReason:         rule.CustomReason,
			PromoCode:            promoPtr,
			IsFallback:           rule.IsFallback,
			IsActive:             true,
		}, orgID, userID); err != nil {
			return nil, err
		}
		_ = s.repo.ActivateServiceForLanding(orgID, rule.RecommendedServiceID, rule.LandingCategory, rule.DefaultSubtitle)
	}
	return sc, nil
}

func (s *service) GenerateScenarioFromServices(mode, name, description string, activate bool, orgID, userID string) ([]models.QuizScenario, error) {
	services, err := s.repo.ListActiveServicesForQuiz(orgID)
	if err != nil {
		return nil, err
	}

	promoCode := s.repo.FindLatestActivePromoCode(orgID)
	var promoPtr *string
	if promoCode != "" {
		promoPtr = &promoCode
	}

	if strings.EqualFold(strings.TrimSpace(mode), "multi") {
		plans := utils.BuildMultiScenarioQuizPlans(services)
		created := make([]models.QuizScenario, 0, len(plans))
		for i, plan := range plans {
			shouldActivate := activate && i == 0
			sc, err := s.persistGeneratedPlan(plan, shouldActivate, promoPtr, orgID, userID)
			if err != nil {
				return nil, err
			}
			created = append(created, *sc)
		}
		cache.Default().InvalidatePrefix("quiz:" + orgID)
		cache.Default().InvalidatePrefix("landing:" + orgID)
		return created, nil
	}

	plan := utils.BuildServiceQuizPlan(services)
	if trimmedName := strings.TrimSpace(name); trimmedName != "" {
		plan.ScenarioName = trimmedName
	}
	if d := strings.TrimSpace(description); d != "" {
		plan.ScenarioDescription = d
	}

	sc, err := s.persistGeneratedPlan(plan, activate, promoPtr, orgID, userID)
	if err != nil {
		return nil, err
	}

	cache.Default().InvalidatePrefix("quiz:" + orgID)
	cache.Default().InvalidatePrefix("landing:" + orgID)
	return []models.QuizScenario{*sc}, nil
}

func (s *service) ListQuestions(orgID, scenarioID string) ([]models.QuizQuestion, error) {
	return s.repo.ListQuestions(orgID, false, scenarioID)
}

func (s *service) CreateQuestion(req models.QuizQuestion, orgID, userID string) (*models.QuizQuestion, error) {
	req.QuestionText = strings.TrimSpace(req.QuestionText)
	if req.QuestionText == "" {
		return nil, ErrInvalidInput
	}
	if req.StepOrder <= 0 {
		req.StepOrder = 1
	}
	now := time.Now()
	req.ID = utils.NewUUID()
	req.OrganizationID = orgID
	req.CreatedAt = now
	req.UpdatedAt = now
	if userID != "" {
		req.CreatedBy = &userID
	}
	if err := s.repo.CreateQuestion(&req, orgID); err != nil {
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return &req, nil
}

func (s *service) UpdateQuestion(id string, req models.QuizQuestion, orgID, userID string) (*models.QuizQuestion, error) {
	req.QuestionText = strings.TrimSpace(req.QuestionText)
	if req.QuestionText == "" {
		return nil, ErrInvalidInput
	}
	if userID != "" {
		req.UpdatedBy = &userID
	}
	if err := s.repo.UpdateQuestion(id, &req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	req.ID = id
	return &req, nil
}

func (s *service) DeleteQuestion(id, orgID, userID string) error {
	if err := s.repo.DeleteQuestion(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return nil
}

func (s *service) CreateOption(req models.QuizOption, orgID string) (*models.QuizOption, error) {
	req.Label = strings.TrimSpace(req.Label)
	req.TagKey = strings.ToUpper(strings.TrimSpace(req.TagKey))
	if req.QuestionID == "" || req.Label == "" || req.TagKey == "" {
		return nil, ErrInvalidInput
	}
	now := time.Now()
	req.ID = utils.NewUUID()
	req.CreatedAt = now
	req.UpdatedAt = now
	if err := s.repo.CreateOption(&req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return &req, nil
}

func (s *service) UpdateOption(id string, req models.QuizOption, orgID string) (*models.QuizOption, error) {
	req.Label = strings.TrimSpace(req.Label)
	req.TagKey = strings.ToUpper(strings.TrimSpace(req.TagKey))
	if req.Label == "" || req.TagKey == "" {
		return nil, ErrInvalidInput
	}
	if err := s.repo.UpdateOption(id, &req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	req.ID = id
	return &req, nil
}

func (s *service) DeleteOption(id, orgID string) error {
	if err := s.repo.DeleteOption(id, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return nil
}

func (s *service) ListRules(orgID, scenarioID string) ([]models.QuizRecommendationRule, error) {
	return s.repo.ListRules(orgID, false, scenarioID)
}

func (s *service) CreateRule(req models.QuizRecommendationRule, orgID, userID string) (*models.QuizRecommendationRule, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.CustomHeadline = strings.TrimSpace(req.CustomHeadline)
	req.CustomReason = strings.TrimSpace(req.CustomReason)
	if req.Name == "" || req.RecommendedServiceID == "" || req.CustomHeadline == "" {
		return nil, ErrInvalidInput
	}
	if req.Priority <= 0 {
		req.Priority = 100
	}
	if req.RequiredTags == nil {
		req.RequiredTags = []string{}
	}
	now := time.Now()
	req.ID = utils.NewUUID()
	req.OrganizationID = orgID
	req.CreatedAt = now
	req.UpdatedAt = now
	if userID != "" {
		req.CreatedBy = &userID
	}
	if err := s.repo.CreateRule(&req, orgID); err != nil {
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return &req, nil
}

func (s *service) UpdateRule(id string, req models.QuizRecommendationRule, orgID, userID string) (*models.QuizRecommendationRule, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.CustomHeadline = strings.TrimSpace(req.CustomHeadline)
	req.CustomReason = strings.TrimSpace(req.CustomReason)
	if req.Name == "" || req.RecommendedServiceID == "" || req.CustomHeadline == "" {
		return nil, ErrInvalidInput
	}
	if req.RequiredTags == nil {
		req.RequiredTags = []string{}
	}
	if userID != "" {
		req.UpdatedBy = &userID
	}
	if err := s.repo.UpdateRule(id, &req, orgID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	req.ID = id
	return &req, nil
}

func (s *service) DeleteRule(id, orgID, userID string) error {
	if err := s.repo.DeleteRule(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("quiz:" + orgID)
	return nil
}

func (s *service) GetAnalytics(orgID string) (*models.QuizAnalytics, error) {
	return s.repo.GetAnalytics(orgID)
}
