package repositories

import (
	"context"
	"fmt"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ComponentRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Component, int64, error)
	FindActive(ctx context.Context) ([]models.Component, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Component, error)
	Create(ctx context.Context, component *models.Component) error
	Update(ctx context.Context, component *models.Component) error
	Delete(ctx context.Context, id uuid.UUID) error
	Reorder(ctx context.Context, ids []uuid.UUID) error
}

type componentRepository struct {
	db *gorm.DB
}

func NewComponentRepository(db *gorm.DB) ComponentRepository {
	return &componentRepository{db: db}
}

func (r *componentRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Component, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.Component{})

	if search := strings.TrimSpace(query.Search); search != "" {
		like := "%" + search + "%"
		base = base.Where("code ILIKE ? OR name ILIKE ? OR description ILIKE ?", like, like, like)
	}

	page := query.Page
	if page < 1 {
		page = 1
	}

	limit := query.Limit
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var order string
	if strings.EqualFold(query.Order, "asc") {
		order = "ASC"
	} else {
		order = "DESC"
	}

	sortBy := "created_at"
	switch query.SortBy {
	case "code", "name", "category", "weight", "is_active", "created_at", "updated_at":
		sortBy = query.SortBy
	case "order":
		sortBy = `"order"`
	}

	var components []models.Component
	if err := base.
		Order(fmt.Sprintf("%s %s, id %s", sortBy, order, order)).
		Limit(limit).
		Offset(offset).
		Find(&components).Error; err != nil {
		return nil, 0, err
	}

	return components, total, nil
}

func (r *componentRepository) FindActive(ctx context.Context) ([]models.Component, error) {
	var components []models.Component
	if err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order(`"order" ASC, code ASC`).
		Find(&components).Error; err != nil {
		return nil, err
	}

	return components, nil
}

func (r *componentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Component, error) {
	var component models.Component
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&component).Error; err != nil {
		return nil, err
	}

	return &component, nil
}

func (r *componentRepository) Create(ctx context.Context, component *models.Component) error {
	if err := r.db.WithContext(ctx).Create(component).Error; err != nil {
		return err
	}

	return nil
}

func (r *componentRepository) Update(ctx context.Context, component *models.Component) error {
	if err := r.db.WithContext(ctx).Save(component).Error; err != nil {
		return err
	}

	return nil
}

func (r *componentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.Component{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}

func (r *componentRepository) Reorder(ctx context.Context, ids []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, id := range ids {
			result := tx.Model(&models.Component{}).
				Where("id = ?", id).
				Update("order", i)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
		}

		return nil
	})
}
