package repositories

import (
	"context"

	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AcademicYearRepository interface {
	FindAll(ctx context.Context) ([]models.AcademicYear, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.AcademicYear, error)
	FindActive(ctx context.Context) (*models.AcademicYear, error)
	Create(ctx context.Context, year *models.AcademicYear) error
	Update(ctx context.Context, year *models.AcademicYear) error
	Delete(ctx context.Context, id uuid.UUID) error
	SetActive(ctx context.Context, id uuid.UUID) error
}

type academicYearRepository struct {
	db *gorm.DB
}

func NewAcademicYearRepository(db *gorm.DB) AcademicYearRepository {
	return &academicYearRepository{db: db}
}

func (r *academicYearRepository) FindAll(ctx context.Context) ([]models.AcademicYear, error) {
	var years []models.AcademicYear
	if err := r.db.WithContext(ctx).
		Order("is_active DESC, start_date DESC, name DESC").
		Find(&years).Error; err != nil {
		return nil, err
	}

	return years, nil
}

func (r *academicYearRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.AcademicYear, error) {
	var year models.AcademicYear
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&year).Error; err != nil {
		return nil, err
	}

	return &year, nil
}

func (r *academicYearRepository) FindActive(ctx context.Context) (*models.AcademicYear, error) {
	var year models.AcademicYear
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).First(&year).Error; err != nil {
		return nil, err
	}

	return &year, nil
}

func (r *academicYearRepository) Create(ctx context.Context, year *models.AcademicYear) error {
	if err := r.db.WithContext(ctx).Create(year).Error; err != nil {
		return err
	}

	return nil
}

func (r *academicYearRepository) Update(ctx context.Context, year *models.AcademicYear) error {
	if err := r.db.WithContext(ctx).Save(year).Error; err != nil {
		return err
	}

	return nil
}

func (r *academicYearRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.AcademicYear{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}

func (r *academicYearRepository) SetActive(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.AcademicYear{}).
			Where("is_active = ?", true).
			Update("is_active", false).Error; err != nil {
			return err
		}

		result := tx.Model(&models.AcademicYear{}).
			Where("id = ?", id).
			Update("is_active", true)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})
}
