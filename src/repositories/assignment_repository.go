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

type AssignmentRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.TeachingAssignment, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.TeachingAssignment, error)
	FindByTeacher(ctx context.Context, teacherID uuid.UUID) ([]models.TeachingAssignment, error)
	Create(ctx context.Context, assignment *models.TeachingAssignment) error
	CreateWithChecklist(ctx context.Context, assignment *models.TeachingAssignment, slots []models.Administration) error
	Update(ctx context.Context, assignment *models.TeachingAssignment) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type assignmentRepository struct {
	db *gorm.DB
}

func NewAssignmentRepository(db *gorm.DB) AssignmentRepository {
	return &assignmentRepository{db: db}
}

func (r *assignmentRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.TeachingAssignment, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.TeachingAssignment{})

	hasSearch := false
	if search := strings.TrimSpace(query.Search); search != "" {
		hasSearch = true
		like := "%" + search + "%"
		base = base.
			Joins("LEFT JOIN users ON users.id = teaching_assignments.teacher_id AND users.deleted_at IS NULL").
			Joins("LEFT JOIN subjects ON subjects.id = teaching_assignments.subject_id AND subjects.deleted_at IS NULL").
			Joins("LEFT JOIN classrooms ON classrooms.id = teaching_assignments.classroom_id AND classrooms.deleted_at IS NULL").
			Where("users.name ILIKE ? OR subjects.name ILIKE ? OR classrooms.name ILIKE ?", like, like, like)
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

	sortBy := "teaching_assignments.created_at"
	switch query.SortBy {
	case "status":
		sortBy = "teaching_assignments.status"
	case "updated_at":
		sortBy = "teaching_assignments.updated_at"
	}

	if hasSearch {
		base = base.Select("teaching_assignments.*")
	}

	var assignments []models.TeachingAssignment
	if err := base.
		Order(fmt.Sprintf("%s %s, teaching_assignments.id %s", sortBy, order, order)).
		Limit(limit).
		Offset(offset).
		Find(&assignments).Error; err != nil {
		return nil, 0, err
	}

	return assignments, total, nil
}

func (r *assignmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.TeachingAssignment, error) {
	var assignment models.TeachingAssignment
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&assignment).Error; err != nil {
		return nil, err
	}

	return &assignment, nil
}

func (r *assignmentRepository) FindByTeacher(ctx context.Context, teacherID uuid.UUID) ([]models.TeachingAssignment, error) {
	var assignments []models.TeachingAssignment
	if err := r.db.WithContext(ctx).
		Where("teacher_id = ?", teacherID).
		Order("created_at DESC").
		Find(&assignments).Error; err != nil {
		return nil, err
	}

	return assignments, nil
}

func (r *assignmentRepository) Create(ctx context.Context, assignment *models.TeachingAssignment) error {
	if err := r.db.WithContext(ctx).Create(assignment).Error; err != nil {
		return err
	}

	return nil
}

func (r *assignmentRepository) CreateWithChecklist(ctx context.Context, assignment *models.TeachingAssignment, slots []models.Administration) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(assignment).Error; err != nil {
			return err
		}

		if len(slots) == 0 {
			return nil
		}

		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&slots).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *assignmentRepository) Update(ctx context.Context, assignment *models.TeachingAssignment) error {
	if err := r.db.WithContext(ctx).Save(assignment).Error; err != nil {
		return err
	}

	return nil
}

func (r *assignmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("assignment_id = ?", id).Delete(&models.Administration{}).Error; err != nil {
			return err
		}

		if err := tx.Delete(&models.TeachingAssignment{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}
