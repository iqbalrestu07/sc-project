package promotion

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
	ErrNotFound     = errors.New("promotion not found")
	ErrInvalidInput = errors.New("invalid promotion data")
)

type Service interface {
	List(orgID string) ([]models.Promotion, error)
	ListActive(orgID string) ([]models.Promotion, error)
	ValidateActiveCode(orgID, code string) (*models.Promotion, error)
	Get(id, orgID string) (*models.Promotion, error)
	Create(req models.Promotion, orgID, userID string) (*models.Promotion, error)
	Update(id string, req models.Promotion, orgID, userID string) (*models.Promotion, error)
	Delete(id, orgID, userID string) error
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

func (s *service) List(orgID string) ([]models.Promotion, error) {
	return s.repo.List(orgID)
}

func (s *service) ListActive(orgID string) ([]models.Promotion, error) {
	now := utils.ToJakarta(time.Now())
	return s.repo.ListActive(orgID, now)
}

func (s *service) ValidateActiveCode(orgID, code string) (*models.Promotion, error) {
	trimmed := strings.ToUpper(strings.TrimSpace(code))
	if trimmed == "" {
		return nil, nil
	}
	now := utils.ToJakarta(time.Now())
	return s.repo.FindActiveByCode(orgID, trimmed, now)
}

func (s *service) Get(id, orgID string) (*models.Promotion, error) {
	p, err := s.repo.Get(id, orgID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *service) Create(req models.Promotion, orgID, userID string) (*models.Promotion, error) {
	if err := normalizeAndValidate(&req); err != nil {
		return nil, err
	}
	now := time.Now()
	req.ID = utils.NewUUID()
	req.CreatedAt = now
	req.UpdatedAt = now
	if userID != "" {
		req.CreatedBy = &userID
	}
	if err := s.repo.Create(&req, orgID); err != nil {
		return nil, err
	}
	cache.Default().InvalidatePrefix("landing:" + orgID)
	return s.Get(req.ID, orgID)
}

func (s *service) Update(id string, req models.Promotion, orgID, userID string) (*models.Promotion, error) {
	if _, err := s.Get(id, orgID); err != nil {
		return nil, err
	}
	if err := normalizeAndValidate(&req); err != nil {
		return nil, err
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
	cache.Default().InvalidatePrefix("landing:" + orgID)
	return s.Get(id, orgID)
}

func (s *service) Delete(id, orgID, userID string) error {
	if err := s.repo.Delete(id, orgID, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	cache.Default().InvalidatePrefix("landing:" + orgID)
	return nil
}

func normalizeAndValidate(p *models.Promotion) error {
	p.Title = strings.TrimSpace(p.Title)
	p.PromoCode = strings.ToUpper(strings.TrimSpace(p.PromoCode))
	if p.Title == "" || p.PromoCode == "" {
		return ErrInvalidInput
	}
	if p.DiscountType == "" {
		p.DiscountType = "percentage"
	}
	if p.DiscountType != "percentage" && p.DiscountType != "fixed_amount" {
		return ErrInvalidInput
	}
	if p.StartsAt.IsZero() {
		p.StartsAt = utils.ToJakarta(time.Now())
	} else {
		p.StartsAt = utils.ToJakarta(p.StartsAt)
	}
	if p.EndsAt.IsZero() {
		p.EndsAt = p.StartsAt.AddDate(0, 1, 0)
	} else {
		p.EndsAt = utils.ToJakarta(p.EndsAt)
	}
	if p.EndsAt.Before(p.StartsAt) {
		return ErrInvalidInput
	}
	return nil
}
