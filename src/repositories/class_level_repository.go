package repositories

import (
	"context"
	"errors"

	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ClassLevelRepository interface {
	FindAll(ctx context.Context) ([]models.ClassLevel, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.ClassLevel, error)
	Create(ctx context.Context, level *models.ClassLevel) error
	Update(ctx context.Context, level *models.ClassLevel) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountClassrooms(ctx context.Context, id uuid.UUID) (int64, error)
}

type classLevelRepository struct {
	db *gorm.DB
}

func NewClassLevelRepository(db *gorm.DB) ClassLevelRepository {
	return &classLevelRepository{db: db}
}

func (r *classLevelRepository) FindAll(ctx context.Context) ([]models.ClassLevel, error) {
	var levels []models.ClassLevel
	if err := r.db.WithContext(ctx).Order(`"order" ASC, name ASC`).Find(&levels).Error; err != nil {
		return nil, err
	}

	return levels, nil
}

func (r *classLevelRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.ClassLevel, error) {
	var level models.ClassLevel
	err := r.db.WithContext(ctx).First(&level, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &level, nil
}

func (r *classLevelRepository) Create(ctx context.Context, level *models.ClassLevel) error {
	return r.db.WithContext(ctx).Create(level).Error
}

func (r *classLevelRepository) Update(ctx context.Context, level *models.ClassLevel) error {
	return r.db.WithContext(ctx).Save(level).Error
}

func (r *classLevelRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.ClassLevel{}, "id = ?", id).Error
}

func (r *classLevelRepository) CountClassrooms(ctx context.Context, id uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Classroom{}).
		Where("class_level_id = ?", id).
		Count(&count).Error

	return count, err
}
