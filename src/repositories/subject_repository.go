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

type SubjectRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Subject, dto.PaginationMeta, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Subject, error)
	Create(ctx context.Context, subject *models.Subject) error
	Update(ctx context.Context, subject *models.Subject) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type subjectRepository struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) SubjectRepository {
	return &subjectRepository{db: db}
}

func (r *subjectRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Subject, dto.PaginationMeta, error) {
	base := r.db.WithContext(ctx).Model(&models.Subject{})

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
		return nil, dto.PaginationMeta{}, err
	}

	var order string
	if strings.EqualFold(query.Order, "asc") {
		order = "ASC"
	} else {
		order = "DESC"
	}

	sortBy := "created_at"
	switch query.SortBy {
	case "code", "name", "is_active", "created_at", "updated_at":
		sortBy = query.SortBy
	}

	var subjects []models.Subject
	if err := base.
		Order(fmt.Sprintf("%s %s, id %s", sortBy, order, order)).
		Limit(limit).
		Offset(offset).
		Find(&subjects).Error; err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	meta := dto.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return subjects, meta, nil
}

func (r *subjectRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Subject, error) {
	var subject models.Subject

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&subject).Error; err != nil {
		return nil, err
	}

	return &subject, nil
}

func (r *subjectRepository) Create(ctx context.Context, subject *models.Subject) error {
	if err := r.db.WithContext(ctx).Create(subject).Error; err != nil {
		return err
	}

	return nil
}

func (r *subjectRepository) Update(ctx context.Context, subject *models.Subject) error {
	if err := r.db.WithContext(ctx).Save(subject).Error; err != nil {
		return err
	}

	return nil
}

func (r *subjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.Subject{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}
