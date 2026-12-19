package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AssignmentRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.TeachingAssignment, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.TeachingAssignment, error)
	FindByTeacher(ctx context.Context, teacherID uuid.UUID) ([]models.TeachingAssignment, error)
	Create(ctx context.Context, assignment *models.TeachingAssignment) error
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
	return nil, 0, helper.NotImplemented("assignment.FindAll")
}

func (r *assignmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.TeachingAssignment, error) {
	return nil, helper.NotImplemented("assignment.FindByID")
}

func (r *assignmentRepository) FindByTeacher(ctx context.Context, teacherID uuid.UUID) ([]models.TeachingAssignment, error) {
	return nil, helper.NotImplemented("assignment.FindByTeacher")
}

func (r *assignmentRepository) Create(ctx context.Context, assignment *models.TeachingAssignment) error {
	return helper.NotImplemented("assignment.Create")
}

func (r *assignmentRepository) Update(ctx context.Context, assignment *models.TeachingAssignment) error {
	return helper.NotImplemented("assignment.Update")
}

func (r *assignmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("assignment.Delete")
}
