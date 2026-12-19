package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ClassroomRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Classroom, int64, error)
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

func (r *classroomRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Classroom, int64, error) {
	return nil, 0, helper.NotImplemented("classroom.FindAll")
}

func (r *classroomRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Classroom, error) {
	return nil, helper.NotImplemented("classroom.FindByID")
}

func (r *classroomRepository) Create(ctx context.Context, classroom *models.Classroom) error {
	return helper.NotImplemented("classroom.Create")
}

func (r *classroomRepository) Update(ctx context.Context, classroom *models.Classroom) error {
	return helper.NotImplemented("classroom.Update")
}

func (r *classroomRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("classroom.Delete")
}
