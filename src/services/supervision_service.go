package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type SupervisionService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.SupervisionResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.SupervisionResponse, error)
	Create(ctx context.Context, supervisorID uuid.UUID, req dto.CreateSupervisionRequest) (*dto.SupervisionResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateSupervisionRequest) (*dto.SupervisionResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	SaveScore(ctx context.Context, supervisionID uuid.UUID, req dto.SupervisionScoreRequest) error
	Finalize(ctx context.Context, supervisionID uuid.UUID, req dto.FinalizeSupervisionRequest) (*dto.SupervisionResponse, error)
}

type supervisionService struct {
	repo       repositories.SupervisionRepository
	rubricRepo repositories.RubricRepository
}

func NewSupervisionService(repo repositories.SupervisionRepository, rubricRepo repositories.RubricRepository) SupervisionService {
	return &supervisionService{repo: repo, rubricRepo: rubricRepo}
}

func (s *supervisionService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.SupervisionResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("supervision.GetAll")
}

func (s *supervisionService) GetByID(ctx context.Context, id uuid.UUID) (*dto.SupervisionResponse, error) {
	return nil, helper.NotImplemented("supervision.GetByID")
}

func (s *supervisionService) Create(ctx context.Context, supervisorID uuid.UUID, req dto.CreateSupervisionRequest) (*dto.SupervisionResponse, error) {
	return nil, helper.NotImplemented("supervision.Create")
}

func (s *supervisionService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateSupervisionRequest) (*dto.SupervisionResponse, error) {
	return nil, helper.NotImplemented("supervision.Update")
}

func (s *supervisionService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("supervision.Delete")
}

func (s *supervisionService) SaveScore(ctx context.Context, supervisionID uuid.UUID, req dto.SupervisionScoreRequest) error {
	return helper.NotImplemented("supervision.SaveScore")
}

func (s *supervisionService) Finalize(ctx context.Context, supervisionID uuid.UUID, req dto.FinalizeSupervisionRequest) (*dto.SupervisionResponse, error) {
	// TODO: hitung skor akhir, predikat, lalu simpan snapshot.
	return nil, helper.NotImplemented("supervision.Finalize")
}
