package repositories

import (
	"context"

	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RubricRepository interface {
	FindAll(ctx context.Context) ([]models.Rubric, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Rubric, error)
	Create(ctx context.Context, rubric *models.Rubric) error
	Update(ctx context.Context, rubric *models.Rubric) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type rubricRepository struct {
	db *gorm.DB
}

func NewRubricRepository(db *gorm.DB) RubricRepository {
	return &rubricRepository{db: db}
}

func (r *rubricRepository) FindAll(ctx context.Context) ([]models.Rubric, error) {
	return nil, helper.NotImplemented("rubric.FindAll")
}

func (r *rubricRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Rubric, error) {
	return nil, helper.NotImplemented("rubric.FindByID")
}

func (r *rubricRepository) Create(ctx context.Context, rubric *models.Rubric) error {
	return helper.NotImplemented("rubric.Create")
}

func (r *rubricRepository) Update(ctx context.Context, rubric *models.Rubric) error {
	return helper.NotImplemented("rubric.Update")
}

func (r *rubricRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("rubric.Delete")
}
