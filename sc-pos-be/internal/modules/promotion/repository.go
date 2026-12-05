package promotion

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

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

const selectColumns = `
	id, title, subtitle, description, banner_image_url, terms_conditions,
	promo_code, discount_type, discount_value, starts_at, ends_at,
	is_active, organization_id, created_by, updated_by, created_at, updated_at
`

func (r *Repository) List(orgID string) ([]models.Promotion, error) {
	rows, err := r.db.Query(`
		SELECT `+selectColumns+`
		FROM promotions
		WHERE (organization_id = $1 OR ($1::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
		ORDER BY is_active DESC, ends_at ASC, created_at DESC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("failed to query promotions: %w", err)
	}
	defer rows.Close()

	return scanPromotions(rows)
}

func (r *Repository) ListActive(orgID string, jakartaNow time.Time) ([]models.Promotion, error) {
	rows, err := r.db.Query(`
		SELECT `+selectColumns+`
		FROM promotions
		WHERE (organization_id = $1 OR ($1::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
		  AND is_active = true
		  AND starts_at <= $2
		  AND ends_at >= $2
		ORDER BY ends_at ASC, created_at DESC
	`, orgID, jakartaNow)
	if err != nil {
		return nil, fmt.Errorf("failed to query active promotions: %w", err)
	}
	defer rows.Close()

	return scanPromotions(rows)
}

func (r *Repository) Get(id, orgID string) (*models.Promotion, error) {
	row := r.db.QueryRow(`
		SELECT `+selectColumns+`
		FROM promotions
		WHERE id = $1
		  AND (organization_id = $2 OR ($2::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
	`, id, orgID)
	p, err := scanPromotion(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) FindActiveByCode(orgID, code string, jakartaNow time.Time) (*models.Promotion, error) {
	row := r.db.QueryRow(`
		SELECT `+selectColumns+`
		FROM promotions
		WHERE (organization_id = $1 OR ($1::text = '' AND organization_id IS NULL))
		  AND UPPER(promo_code) = UPPER($2)
		  AND deleted_at IS NULL
		  AND is_active = true
		  AND starts_at <= $3
		  AND ends_at >= $3
		LIMIT 1
	`, orgID, strings.TrimSpace(code), jakartaNow)
	p, err := scanPromotion(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Create(p *models.Promotion, orgID string) error {
	_, err := r.db.Exec(`
		INSERT INTO promotions (
			id, title, subtitle, description, banner_image_url, terms_conditions,
			promo_code, discount_type, discount_value, starts_at, ends_at,
			is_active, organization_id, created_by, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`, p.ID, p.Title, nullablePtr(p.Subtitle), nullablePtr(p.Description),
		nullablePtr(p.BannerImageURL), nullablePtr(p.TermsConditions),
		p.PromoCode, p.DiscountType, p.DiscountValue, p.StartsAt, p.EndsAt,
		p.IsActive, nullableStr(orgID), nullablePtr(p.CreatedBy), p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create promotion: %w", err)
	}
	return nil
}

func (r *Repository) Update(id string, p *models.Promotion, orgID string) error {
	res, err := r.db.Exec(`
		UPDATE promotions
		SET title = $1, subtitle = $2, description = $3, banner_image_url = $4,
		    terms_conditions = $5, promo_code = $6, discount_type = $7, discount_value = $8,
		    starts_at = $9, ends_at = $10, is_active = $11, updated_by = $12, updated_at = NOW()
		WHERE id = $13
		  AND (organization_id = $14 OR ($14::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
	`, p.Title, nullablePtr(p.Subtitle), nullablePtr(p.Description),
		nullablePtr(p.BannerImageURL), nullablePtr(p.TermsConditions),
		p.PromoCode, p.DiscountType, p.DiscountValue, p.StartsAt, p.EndsAt,
		p.IsActive, nullablePtr(p.UpdatedBy), id, orgID)
	if err != nil {
		return fmt.Errorf("failed to update promotion: %w", err)
	}
	return checkRows(res)
}

func (r *Repository) Delete(id, orgID, userID string) error {
	res, err := r.db.Exec(`
		UPDATE promotions
		SET deleted_at = NOW(), is_active = false, updated_by = $3
		WHERE id = $1
		  AND (organization_id = $2 OR ($2::text = '' AND organization_id IS NULL))
		  AND deleted_at IS NULL
	`, id, orgID, nullableStr(userID))
	if err != nil {
		return fmt.Errorf("failed to delete promotion: %w", err)
	}
	return checkRows(res)
}

type promoScanner interface {
	Scan(dest ...interface{}) error
}

func scanPromotion(scanner promoScanner) (models.Promotion, error) {
	var p models.Promotion
	var subtitle, desc, bannerURL, terms, orgID, createdBy, updatedBy sql.NullString
	err := scanner.Scan(
		&p.ID, &p.Title, &subtitle, &desc, &bannerURL, &terms,
		&p.PromoCode, &p.DiscountType, &p.DiscountValue, &p.StartsAt, &p.EndsAt,
		&p.IsActive, &orgID, &createdBy, &updatedBy, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return models.Promotion{}, err
	}
	if subtitle.Valid {
		p.Subtitle = &subtitle.String
	}
	if desc.Valid {
		p.Description = &desc.String
	}
	if bannerURL.Valid {
		p.BannerImageURL = &bannerURL.String
	}
	if terms.Valid {
		p.TermsConditions = &terms.String
	}
	if orgID.Valid {
		p.OrganizationID = orgID.String
	}
	if createdBy.Valid {
		p.CreatedBy = &createdBy.String
	}
	if updatedBy.Valid {
		p.UpdatedBy = &updatedBy.String
	}
	p.StartsAt = utils.JakartaWallClock(p.StartsAt)
	p.EndsAt = utils.JakartaWallClock(p.EndsAt)
	return p, nil
}

func scanPromotions(rows *sql.Rows) ([]models.Promotion, error) {
	var list []models.Promotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read promotions: %w", err)
	}
	if list == nil {
		list = []models.Promotion{}
	}
	return list, nil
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
