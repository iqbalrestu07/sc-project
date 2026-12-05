package skin_quiz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sc-pos/backend/internal/database"
	"github.com/sc-pos/backend/internal/models"
	"github.com/sc-pos/backend/internal/utils"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() *Repository {
	return &Repository{db: database.DB}
}

func (r *Repository) ListScenarios(orgID string) ([]models.QuizScenario, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, s.description, s.is_active, s.organization_id, s.created_at, s.updated_at,
		       COALESCE((SELECT COUNT(*) FROM quiz_questions q WHERE q.scenario_id = s.id AND q.deleted_at IS NULL), 0) AS question_count,
		       COALESCE((SELECT COUNT(*) FROM quiz_recommendation_rules r WHERE r.scenario_id = s.id AND r.deleted_at IS NULL), 0) AS rule_count
		FROM quiz_scenarios s
		WHERE s.organization_id = $1 AND s.deleted_at IS NULL
		ORDER BY s.is_active DESC, s.created_at ASC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to query quiz scenarios: %w", err)
	}
	defer rows.Close()

	var scenarios []models.QuizScenario
	for rows.Next() {
		var sc models.QuizScenario
		var desc sql.NullString
		if err := rows.Scan(&sc.ID, &sc.Name, &desc, &sc.IsActive, &sc.OrganizationID, &sc.CreatedAt, &sc.UpdatedAt, &sc.QuestionCount, &sc.RuleCount); err != nil {
			return nil, fmt.Errorf("failed to scan quiz scenario: %w", err)
		}
		if desc.Valid {
			sc.Description = &desc.String
		}
		scenarios = append(scenarios, sc)
	}
	if scenarios == nil {
		scenarios = []models.QuizScenario{}
	}
	return scenarios, rows.Err()
}

func (r *Repository) GetScenario(id, orgID string) (*models.QuizScenario, error) {
	var sc models.QuizScenario
	var desc sql.NullString
	err := r.db.QueryRow(`
		SELECT id, name, description, is_active, organization_id, created_at, updated_at
		FROM quiz_scenarios
		WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL
	`, id, orgID).Scan(&sc.ID, &sc.Name, &desc, &sc.IsActive, &sc.OrganizationID, &sc.CreatedAt, &sc.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		sc.Description = &desc.String
	}
	return &sc, nil
}

func (r *Repository) GetActiveScenarioID(orgID string) (*string, error) {
	var id string
	err := r.db.QueryRow(`
		SELECT id FROM quiz_scenarios
		WHERE organization_id = $1 AND is_active = true AND deleted_at IS NULL
		ORDER BY updated_at DESC LIMIT 1
	`, orgID).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (r *Repository) CreateScenario(sc *models.QuizScenario, orgID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if sc.IsActive {
		if _, err := tx.Exec(`
			UPDATE quiz_scenarios SET is_active = false, updated_at = NOW()
			WHERE organization_id = $1 AND deleted_at IS NULL
		`, orgID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`
		INSERT INTO quiz_scenarios (id, name, description, is_active, organization_id, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, sc.ID, sc.Name, nullablePtr(sc.Description), sc.IsActive, orgID, nullablePtr(sc.CreatedBy), sc.CreatedAt, sc.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) UpdateScenario(id string, sc *models.QuizScenario, orgID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if sc.IsActive {
		if _, err := tx.Exec(`
			UPDATE quiz_scenarios SET is_active = false, updated_at = NOW()
			WHERE organization_id = $1 AND id <> $2 AND deleted_at IS NULL
		`, orgID, id); err != nil {
			return err
		}
	}

	res, err := tx.Exec(`
		UPDATE quiz_scenarios
		SET name = $1, description = $2, is_active = $3, updated_by = $4, updated_at = NOW()
		WHERE id = $5 AND organization_id = $6 AND deleted_at IS NULL
	`, sc.Name, nullablePtr(sc.Description), sc.IsActive, nullablePtr(sc.UpdatedBy), id, orgID)
	if err != nil {
		return err
	}
	if err := checkRows(res); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) SetScenarioActive(id, orgID, userID string, active bool) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if active {
		if _, err := tx.Exec(`
			UPDATE quiz_scenarios SET is_active = false, updated_at = NOW()
			WHERE organization_id = $1 AND id <> $2 AND deleted_at IS NULL
		`, orgID, id); err != nil {
			return err
		}
	}

	res, err := tx.Exec(`
		UPDATE quiz_scenarios
		SET is_active = $1, updated_by = $2, updated_at = NOW()
		WHERE id = $3 AND organization_id = $4 AND deleted_at IS NULL
	`, active, nullableStr(userID), id, orgID)
	if err != nil {
		return err
	}
	if err := checkRows(res); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) DeleteScenario(id, orgID, userID string) error {
	res, err := r.db.Exec(`
		UPDATE quiz_scenarios
		SET deleted_at = NOW(), is_active = false, updated_by = $3
		WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL
	`, id, orgID, nullableStr(userID))
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) ListActiveServicesForQuiz(orgID string) ([]utils.QuizServiceInput, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.name, COALESCE(c.name, ''), COALESCE(s.description, ''), COALESCE(s.duration_minutes, 60)
		FROM services s
		LEFT JOIN service_categories c ON c.id = s.category_id
		WHERE s.organization_id = $1
		  AND s.deleted_at IS NULL
		  AND COALESCE(s.is_active, true) = true
		ORDER BY s.name ASC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []utils.QuizServiceInput
	for rows.Next() {
		var item utils.QuizServiceInput
		if err := rows.Scan(&item.ID, &item.Name, &item.CategoryName, &item.Description, &item.DurationMinutes); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) FindLatestActivePromoCode(orgID string) string {
	var code string
	_ = r.db.QueryRow(`
		SELECT promo_code FROM promotions
		WHERE organization_id = $1 AND deleted_at IS NULL AND is_active = true
		ORDER BY created_at DESC LIMIT 1
	`, orgID).Scan(&code)
	return code
}

func (r *Repository) ActivateServiceForLanding(orgID, serviceID, landingCategory, defaultSubtitle string) error {
	_, err := r.db.Exec(`
		UPDATE services
		SET show_on_landing = true,
		    landing_category = COALESCE(NULLIF(landing_category, ''), $1),
		    subtitle = COALESCE(NULLIF(subtitle, ''), $2),
		    updated_at = NOW()
		WHERE id = $3 AND organization_id = $4 AND deleted_at IS NULL
	`, landingCategory, defaultSubtitle, serviceID, orgID)
	return err
}

func (r *Repository) ListQuestions(orgID string, activeOnly bool, scenarioID string) ([]models.QuizQuestion, error) {
	query := `
		SELECT q.id, q.scenario_id, q.step_order, q.question_text, q.subtitle, q.is_active, q.organization_id, q.created_at, q.updated_at
		FROM quiz_questions q
		LEFT JOIN quiz_scenarios sc ON sc.id = q.scenario_id
		WHERE (q.organization_id = $1 OR ($1::text = '' AND q.organization_id IS NULL))
		  AND q.deleted_at IS NULL
	`
	args := []interface{}{orgID}
	if scenarioID != "" {
		args = append(args, scenarioID)
		query += fmt.Sprintf(` AND q.scenario_id = $%d`, len(args))
	} else if activeOnly {
		query += ` AND sc.is_active = true AND sc.deleted_at IS NULL`
	}
	if activeOnly {
		query += ` AND q.is_active = true`
	}
	query += ` ORDER BY q.step_order ASC, q.created_at ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query quiz questions: %w", err)
	}
	defer rows.Close()

	var questions []models.QuizQuestion
	qIndex := make(map[string]int)
	for rows.Next() {
		var q models.QuizQuestion
		var scID, subtitle sql.NullString
		if err := rows.Scan(&q.ID, &scID, &q.StepOrder, &q.QuestionText, &subtitle, &q.IsActive, &q.OrganizationID, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan quiz question: %w", err)
		}
		if scID.Valid {
			q.ScenarioID = &scID.String
		}
		if subtitle.Valid {
			q.Subtitle = &subtitle.String
		}
		q.Options = []models.QuizOption{}
		qIndex[q.ID] = len(questions)
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read quiz questions: %w", err)
	}
	if len(questions) == 0 {
		return []models.QuizQuestion{}, nil
	}

	optQuery := `
		SELECT o.id, o.question_id, o.label, o.description, o.icon_name, o.tag_key, o.sort_order, o.created_at, o.updated_at
		FROM quiz_options o
		JOIN quiz_questions q ON q.id = o.question_id
		WHERE (q.organization_id = $1 OR ($1::text = '' AND q.organization_id IS NULL))
		  AND q.deleted_at IS NULL
	`
	optArgs := []interface{}{orgID}
	if scenarioID != "" {
		optArgs = append(optArgs, scenarioID)
		optQuery += fmt.Sprintf(` AND q.scenario_id = $%d`, len(optArgs))
	}
	optQuery += ` ORDER BY o.sort_order ASC, o.created_at ASC`

	optRows, err := r.db.Query(optQuery, optArgs...)
	if err != nil {
		return nil, fmt.Errorf("failed to query quiz options: %w", err)
	}
	defer optRows.Close()

	for optRows.Next() {
		var opt models.QuizOption
		var desc, icon sql.NullString
		if err := optRows.Scan(&opt.ID, &opt.QuestionID, &opt.Label, &desc, &icon, &opt.TagKey, &opt.SortOrder, &opt.CreatedAt, &opt.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan quiz option: %w", err)
		}
		if desc.Valid {
			opt.Description = &desc.String
		}
		if icon.Valid {
			opt.IconName = &icon.String
		}
		if idx, ok := qIndex[opt.QuestionID]; ok {
			questions[idx].Options = append(questions[idx].Options, opt)
		}
	}
	return questions, optRows.Err()
}

func (r *Repository) CreateQuestion(q *models.QuizQuestion, orgID string) error {
	_, err := r.db.Exec(`
		INSERT INTO quiz_questions (id, scenario_id, step_order, question_text, subtitle, is_active, organization_id, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, q.ID, nullablePtr(q.ScenarioID), q.StepOrder, q.QuestionText, nullablePtr(q.Subtitle), q.IsActive, orgID, nullablePtr(q.CreatedBy), q.CreatedAt, q.UpdatedAt)
	return err
}

func (r *Repository) UpdateQuestion(id string, q *models.QuizQuestion, orgID string) error {
	res, err := r.db.Exec(`
		UPDATE quiz_questions
		SET step_order = $1, question_text = $2, subtitle = $3, is_active = $4, updated_by = $5, updated_at = NOW()
		WHERE id = $6 AND organization_id = $7 AND deleted_at IS NULL
	`, q.StepOrder, q.QuestionText, nullablePtr(q.Subtitle), q.IsActive, nullablePtr(q.UpdatedBy), id, orgID)
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) DeleteQuestion(id, orgID, userID string) error {
	res, err := r.db.Exec(`
		UPDATE quiz_questions
		SET deleted_at = NOW(), is_active = false, updated_by = $3
		WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL
	`, id, orgID, nullableStr(userID))
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) CreateOption(o *models.QuizOption, orgID string) error {
	var exists bool
	if err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM quiz_questions WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL)`, o.QuestionID, orgID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return sql.ErrNoRows
	}
	_, err := r.db.Exec(`
		INSERT INTO quiz_options (id, question_id, label, description, icon_name, tag_key, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, o.ID, o.QuestionID, o.Label, nullablePtr(o.Description), nullablePtr(o.IconName), o.TagKey, o.SortOrder, o.CreatedAt, o.UpdatedAt)
	return err
}

func (r *Repository) UpdateOption(id string, o *models.QuizOption, orgID string) error {
	res, err := r.db.Exec(`
		UPDATE quiz_options o
		SET label = $1, description = $2, icon_name = $3, tag_key = $4, sort_order = $5, updated_at = NOW()
		FROM quiz_questions q
		WHERE o.id = $6 AND o.question_id = q.id AND q.organization_id = $7 AND q.deleted_at IS NULL
	`, o.Label, nullablePtr(o.Description), nullablePtr(o.IconName), o.TagKey, o.SortOrder, id, orgID)
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) DeleteOption(id, orgID string) error {
	res, err := r.db.Exec(`
		DELETE FROM quiz_options o
		USING quiz_questions q
		WHERE o.id = $1 AND o.question_id = q.id AND q.organization_id = $2 AND q.deleted_at IS NULL
	`, id, orgID)
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) ListRules(orgID string, activeOnly bool, scenarioID string) ([]models.QuizRecommendationRule, error) {
	query := `
		SELECT r.id, r.scenario_id, r.name, r.priority, r.required_tags, r.recommended_service_id,
		       r.custom_headline, r.custom_reason, r.promo_code, r.is_fallback, r.is_active,
		       r.organization_id, r.created_at, r.updated_at,
		       s.id, s.slug, s.name, s.subtitle, s.landing_category, c.name,
		       s.description, s.duration_minutes, s.icon_key, COALESCE(s.is_featured, false), COALESCE(s.sort_order, 0)
		FROM quiz_recommendation_rules r
		LEFT JOIN quiz_scenarios sc ON sc.id = r.scenario_id
		LEFT JOIN services s ON s.id = r.recommended_service_id AND s.deleted_at IS NULL
		LEFT JOIN service_categories c ON c.id = s.category_id
		WHERE (r.organization_id = $1 OR ($1::text = '' AND r.organization_id IS NULL))
		  AND r.deleted_at IS NULL
	`
	args := []interface{}{orgID}
	if scenarioID != "" {
		args = append(args, scenarioID)
		query += fmt.Sprintf(` AND r.scenario_id = $%d`, len(args))
	} else if activeOnly {
		query += ` AND sc.is_active = true AND sc.deleted_at IS NULL`
	}
	if activeOnly {
		query += ` AND r.is_active = true`
	}
	query += ` ORDER BY r.priority ASC, r.created_at ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query quiz rules: %w", err)
	}
	defer rows.Close()

	var rules []models.QuizRecommendationRule
	for rows.Next() {
		var rule models.QuizRecommendationRule
		var tagsRaw []byte
		var scID, promoCode sql.NullString
		var svcID, svcSlug, svcName, svcSubtitle, svcCat, svcCatName, svcDesc, svcIcon sql.NullString
		var svcDur sql.NullInt64
		var svcFeat sql.NullBool
		var svcSort sql.NullInt64

		if err := rows.Scan(
			&rule.ID, &scID, &rule.Name, &rule.Priority, &tagsRaw, &rule.RecommendedServiceID,
			&rule.CustomHeadline, &rule.CustomReason, &promoCode, &rule.IsFallback, &rule.IsActive,
			&rule.OrganizationID, &rule.CreatedAt, &rule.UpdatedAt,
			&svcID, &svcSlug, &svcName, &svcSubtitle, &svcCat, &svcCatName,
			&svcDesc, &svcDur, &svcIcon, &svcFeat, &svcSort,
		); err != nil {
			return nil, fmt.Errorf("failed to scan quiz rule: %w", err)
		}
		if scID.Valid {
			rule.ScenarioID = &scID.String
		}
		if len(tagsRaw) > 0 {
			_ = json.Unmarshal(tagsRaw, &rule.RequiredTags)
		}
		if rule.RequiredTags == nil {
			rule.RequiredTags = []string{}
		}
		if promoCode.Valid {
			rule.PromoCode = &promoCode.String
		}
		if svcID.Valid {
			svc := &models.PublicLandingService{
				ID:              svcID.String,
				Name:            svcName.String,
				DurationMinutes: int(svcDur.Int64),
				IsFeatured:      svcFeat.Bool,
				SortOrder:       int(svcSort.Int64),
			}
			if svcSlug.Valid {
				svc.Slug = &svcSlug.String
			}
			if svcSubtitle.Valid {
				svc.Subtitle = &svcSubtitle.String
			}
			if svcCat.Valid {
				svc.LandingCategory = &svcCat.String
			}
			if svcCatName.Valid {
				svc.CategoryName = &svcCatName.String
			}
			if svcDesc.Valid {
				svc.Description = &svcDesc.String
			}
			if svcIcon.Valid {
				svc.IconKey = &svcIcon.String
			}
			rule.Service = svc
		}
		rules = append(rules, rule)
	}
	if rules == nil {
		rules = []models.QuizRecommendationRule{}
	}
	return rules, rows.Err()
}

func (r *Repository) CreateRule(rule *models.QuizRecommendationRule, orgID string) error {
	tagsJSON, err := json.Marshal(rule.RequiredTags)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		INSERT INTO quiz_recommendation_rules (
			id, scenario_id, name, priority, required_tags, recommended_service_id,
			custom_headline, custom_reason, promo_code, is_fallback, is_active,
			organization_id, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, rule.ID, nullablePtr(rule.ScenarioID), rule.Name, rule.Priority, string(tagsJSON), rule.RecommendedServiceID,
		rule.CustomHeadline, rule.CustomReason, nullablePtr(rule.PromoCode), rule.IsFallback, rule.IsActive,
		orgID, nullablePtr(rule.CreatedBy), rule.CreatedAt, rule.UpdatedAt)
	return err
}

func (r *Repository) UpdateRule(id string, rule *models.QuizRecommendationRule, orgID string) error {
	tagsJSON, err := json.Marshal(rule.RequiredTags)
	if err != nil {
		return err
	}
	res, err := r.db.Exec(`
		UPDATE quiz_recommendation_rules
		SET name = $1, priority = $2, required_tags = $3, recommended_service_id = $4,
		    custom_headline = $5, custom_reason = $6, promo_code = $7, is_fallback = $8, is_active = $9,
		    updated_by = $10, updated_at = NOW()
		WHERE id = $11 AND organization_id = $12 AND deleted_at IS NULL
	`, rule.Name, rule.Priority, string(tagsJSON), rule.RecommendedServiceID,
		rule.CustomHeadline, rule.CustomReason, nullablePtr(rule.PromoCode), rule.IsFallback, rule.IsActive,
		nullablePtr(rule.UpdatedBy), id, orgID)
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) DeleteRule(id, orgID, userID string) error {
	res, err := r.db.Exec(`
		UPDATE quiz_recommendation_rules
		SET deleted_at = NOW(), is_active = false, updated_by = $3
		WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL
	`, id, orgID, nullableStr(userID))
	if err != nil {
		return err
	}
	return checkRows(res)
}

func (r *Repository) CreateSubmission(sub *models.QuizSubmission, orgID string) error {
	tagsJSON, err := json.Marshal(sub.SelectedTags)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`
		INSERT INTO quiz_submissions (id, scenario_id, session_token, selected_tags, matched_rule_id, recommended_service_id, organization_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, sub.ID, nullablePtr(sub.ScenarioID), nullablePtr(sub.SessionToken), string(tagsJSON), nullablePtr(sub.MatchedRuleID), nullablePtr(sub.RecommendedServiceID), orgID, sub.CreatedAt)
	return err
}

func (r *Repository) GetAnalytics(orgID string) (*models.QuizAnalytics, error) {
	analytics := &models.QuizAnalytics{
		TopTags:             []models.QuizTagStat{},
		TopRecommendedNames: []models.QuizServiceStat{},
	}

	if err := r.db.QueryRow(`
		SELECT COUNT(*) FROM quiz_submissions WHERE organization_id = $1
	`, orgID).Scan(&analytics.TotalSubmissions); err != nil {
		return nil, err
	}

	if err := r.db.QueryRow(`
		SELECT COUNT(*)
		FROM appointments
		WHERE organization_id = $1
		  AND quiz_submission_id IS NOT NULL
		  AND deleted_at IS NULL
	`, orgID).Scan(&analytics.ConvertedBookings); err != nil {
		return nil, err
	}

	if analytics.TotalSubmissions > 0 {
		analytics.ConversionRatePct = float64(analytics.ConvertedBookings) * 100 / float64(analytics.TotalSubmissions)
	}

	tagRows, err := r.db.Query(`
		SELECT tag, COUNT(*) AS cnt
		FROM quiz_submissions, jsonb_array_elements_text(selected_tags) AS tag
		WHERE organization_id = $1
		GROUP BY tag
		ORDER BY cnt DESC
		LIMIT 10
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer tagRows.Close()
	for tagRows.Next() {
		var stat models.QuizTagStat
		if err := tagRows.Scan(&stat.TagKey, &stat.Count); err != nil {
			return nil, err
		}
		analytics.TopTags = append(analytics.TopTags, stat)
	}

	svcRows, err := r.db.Query(`
		SELECT qs.recommended_service_id, COALESCE(s.name, 'Layanan'), COUNT(*) AS cnt
		FROM quiz_submissions qs
		LEFT JOIN services s ON s.id = qs.recommended_service_id
		WHERE qs.organization_id = $1 AND qs.recommended_service_id IS NOT NULL
		GROUP BY qs.recommended_service_id, s.name
		ORDER BY cnt DESC
		LIMIT 10
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer svcRows.Close()
	for svcRows.Next() {
		var stat models.QuizServiceStat
		if err := svcRows.Scan(&stat.ServiceID, &stat.ServiceName, &stat.Count); err != nil {
			return nil, err
		}
		analytics.TopRecommendedNames = append(analytics.TopRecommendedNames, stat)
	}

	return analytics, nil
}

func nullableStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullablePtr(s *string) interface{} {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	return trimmed
}

func checkRows(result sql.Result) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
