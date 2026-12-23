package repositories

import (
	"context"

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
	var rubrics []models.Rubric
	if err := r.db.WithContext(ctx).
		Order(`"order" ASC, min_score ASC`).
		Find(&rubrics).Error; err != nil {
		return nil, err
	}

	return rubrics, nil
}

func (r *rubricRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Rubric, error) {
	var rubric models.Rubric
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&rubric).Error; err != nil {
		return nil, err
	}

	return &rubric, nil
}

func (r *rubricRepository) Create(ctx context.Context, rubric *models.Rubric) error {
	if err := r.db.WithContext(ctx).Create(rubric).Error; err != nil {
		return err
	}

	return nil
}

func (r *rubricRepository) Update(ctx context.Context, rubric *models.Rubric) error {
	if err := r.db.WithContext(ctx).Save(rubric).Error; err != nil {
		return err
	}

	return nil
}

func (r *rubricRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.Rubric{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}
