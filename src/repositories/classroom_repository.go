package repositories

import (
	"context"
	"fmt"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ClassroomRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Classroom, dto.PaginationMeta, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Classroom, error)
	Create(ctx context.Context, classroom *models.Classroom) error
	Update(ctx context.Context, classroom *models.Classroom) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type classroomRepository struct {
	db *gorm.DB
}

func NewClassroomRepository(db *gorm.DB) ClassroomRepository {
	return &classroomRepository{db: db}
}

func (r *classroomRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Classroom, dto.PaginationMeta, error) {
	base := r.db.WithContext(ctx).Model(&models.Classroom{})

	if search := strings.TrimSpace(query.Search); search != "" {
		like := "%" + search + "%"
		base = base.Where("classrooms.name ILIKE ?", like)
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

	sortBy := "classrooms.created_at"
	switch query.SortBy {
	case "name":
		sortBy = "classrooms.name"
	case "is_active":
		sortBy = "classrooms.is_active"
	case "class_level":
		base = base.
			Joins("LEFT JOIN class_levels ON class_levels.id = classrooms.class_level_id").
			Select("classrooms.*")
	}

	orderClause := fmt.Sprintf("%s %s, classrooms.id %s", sortBy, order, order)
	if query.SortBy == "class_level" {
		orderClause = fmt.Sprintf(
			`class_levels."order" %s, class_levels.name %s, classrooms.name %s, classrooms.id %s`,
			order, order, order, order,
		)
	}

	var classes []models.Classroom
	err := base.
		Preload("ClassLevel").
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&classes).Error

	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	paginationMetaRes := dto.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return classes, paginationMetaRes, nil
}

func (r *classroomRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Classroom, error) {
	var class models.Classroom

	if err := r.db.WithContext(ctx).
		Preload("ClassLevel").
		Where("id = ?", id).
		First(&class).Error; err != nil {
		return nil, err
	}

	return &class, nil
}

func (r *classroomRepository) Create(ctx context.Context, classroom *models.Classroom) error {
	if err := r.db.WithContext(ctx).Create(classroom).Error; err != nil {
		return err
	}

	return nil
}

func (r *classroomRepository) Update(ctx context.Context, classroom *models.Classroom) error {
	if err := r.db.WithContext(ctx).Omit(clause.Associations).Save(classroom).Error; err != nil {
		return err
	}

	return nil
}

func (r *classroomRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.Classroom{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}
