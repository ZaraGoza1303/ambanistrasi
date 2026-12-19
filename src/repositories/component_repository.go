package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ComponentRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Component, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Component, error)
	Create(ctx context.Context, component *models.Component) error
	Update(ctx context.Context, component *models.Component) error
	Delete(ctx context.Context, id uuid.UUID) error
	Reorder(ctx context.Context, ids []uuid.UUID) error
}

type componentRepository struct {
	db *gorm.DB
}

func NewComponentRepository(db *gorm.DB) ComponentRepository {
	return &componentRepository{db: db}
}

func (r *componentRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Component, int64, error) {
	return nil, 0, helper.NotImplemented("component.FindAll")
}

func (r *componentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Component, error) {
	return nil, helper.NotImplemented("component.FindByID")
}

func (r *componentRepository) Create(ctx context.Context, component *models.Component) error {
	return helper.NotImplemented("component.Create")
}

func (r *componentRepository) Update(ctx context.Context, component *models.Component) error {
	return helper.NotImplemented("component.Update")
}

func (r *componentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("component.Delete")
}

func (r *componentRepository) Reorder(ctx context.Context, ids []uuid.UUID) error {
	// TODO: update urutan di transaksi.
	return helper.NotImplemented("component.Reorder")
}
