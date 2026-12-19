package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SupervisionRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Supervision, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Supervision, error)
	FindScores(ctx context.Context, supervisionID uuid.UUID) ([]models.SupervisionScore, error)
	Create(ctx context.Context, supervision *models.Supervision) error
	Update(ctx context.Context, supervision *models.Supervision) error
	UpsertScore(ctx context.Context, score *models.SupervisionScore) error
	Finalize(ctx context.Context, supervision *models.Supervision) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type supervisionRepository struct {
	db *gorm.DB
}

func NewSupervisionRepository(db *gorm.DB) SupervisionRepository {
	return &supervisionRepository{db: db}
}

func (r *supervisionRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Supervision, int64, error) {
	return nil, 0, helper.NotImplemented("supervision.FindAll")
}

func (r *supervisionRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Supervision, error) {
	return nil, helper.NotImplemented("supervision.FindByID")
}

func (r *supervisionRepository) FindScores(ctx context.Context, supervisionID uuid.UUID) ([]models.SupervisionScore, error) {
	return nil, helper.NotImplemented("supervision.FindScores")
}

func (r *supervisionRepository) Create(ctx context.Context, supervision *models.Supervision) error {
	return helper.NotImplemented("supervision.Create")
}

func (r *supervisionRepository) Update(ctx context.Context, supervision *models.Supervision) error {
	return helper.NotImplemented("supervision.Update")
}

func (r *supervisionRepository) UpsertScore(ctx context.Context, score *models.SupervisionScore) error {
	return helper.NotImplemented("supervision.UpsertScore")
}

func (r *supervisionRepository) Finalize(ctx context.Context, supervision *models.Supervision) error {
	// TODO: simpan status, skor akhir, predikat, snapshot (transaksi).
	return helper.NotImplemented("supervision.Finalize")
}

func (r *supervisionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("supervision.Delete")
}
