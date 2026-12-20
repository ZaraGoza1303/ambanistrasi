package repositories

import (
	"context"
	"errors"

	"ambanistrasi/src/models"

	"gorm.io/gorm"
)

type SchoolProfileRepository interface {
	Find(ctx context.Context) (*models.SchoolProfile, error)
	Create(ctx context.Context, profile *models.SchoolProfile) error
	Update(ctx context.Context, profile *models.SchoolProfile) error
}

type schoolProfileRepository struct {
	db *gorm.DB
}

func NewSchoolProfileRepository(db *gorm.DB) SchoolProfileRepository {
	return &schoolProfileRepository{db: db}
}

func (r *schoolProfileRepository) Find(ctx context.Context) (*models.SchoolProfile, error) {
	var profile models.SchoolProfile
	err := r.db.WithContext(ctx).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (r *schoolProfileRepository) Create(ctx context.Context, profile *models.SchoolProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *schoolProfileRepository) Update(ctx context.Context, profile *models.SchoolProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}
