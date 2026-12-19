package repositories

import (
	"context"

	"ambanistrasi/src/helper"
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
	return nil, helper.NotImplemented("academic_year.FindAll")
}

func (r *academicYearRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.AcademicYear, error) {
	return nil, helper.NotImplemented("academic_year.FindByID")
}

func (r *academicYearRepository) FindActive(ctx context.Context) (*models.AcademicYear, error) {
	return nil, helper.NotImplemented("academic_year.FindActive")
}

func (r *academicYearRepository) Create(ctx context.Context, year *models.AcademicYear) error {
	return helper.NotImplemented("academic_year.Create")
}

func (r *academicYearRepository) Update(ctx context.Context, year *models.AcademicYear) error {
	return helper.NotImplemented("academic_year.Update")
}

func (r *academicYearRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("academic_year.Delete")
}

func (r *academicYearRepository) SetActive(ctx context.Context, id uuid.UUID) error {
	// TODO: reset is_active lalu aktifkan id ini (transaksi).
	return helper.NotImplemented("academic_year.SetActive")
}
