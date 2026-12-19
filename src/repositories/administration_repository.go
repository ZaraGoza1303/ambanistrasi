package repositories

import (
	"context"

	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AdministrationRepository interface {
	FindByAssignment(ctx context.Context, assignmentID uuid.UUID) ([]models.Administration, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Administration, error)
	FindByAssignmentAndComponent(ctx context.Context, assignmentID, componentID uuid.UUID) (*models.Administration, error)
	Create(ctx context.Context, administration *models.Administration) error
	Update(ctx context.Context, administration *models.Administration) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.AdministrationStatus, reviewedBy uuid.UUID, reviewNote string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type administrationRepository struct {
	db *gorm.DB
}

func NewAdministrationRepository(db *gorm.DB) AdministrationRepository {
	return &administrationRepository{db: db}
}

func (r *administrationRepository) FindByAssignment(ctx context.Context, assignmentID uuid.UUID) ([]models.Administration, error) {
	return nil, helper.NotImplemented("administration.FindByAssignment")
}

func (r *administrationRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Administration, error) {
	return nil, helper.NotImplemented("administration.FindByID")
}

func (r *administrationRepository) FindByAssignmentAndComponent(ctx context.Context, assignmentID, componentID uuid.UUID) (*models.Administration, error) {
	return nil, helper.NotImplemented("administration.FindByAssignmentAndComponent")
}

func (r *administrationRepository) Create(ctx context.Context, administration *models.Administration) error {
	return helper.NotImplemented("administration.Create")
}

func (r *administrationRepository) Update(ctx context.Context, administration *models.Administration) error {
	return helper.NotImplemented("administration.Update")
}

func (r *administrationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.AdministrationStatus, reviewedBy uuid.UUID, reviewNote string) error {
	return helper.NotImplemented("administration.UpdateStatus")
}

func (r *administrationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("administration.Delete")
}
