package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type RubricService interface {
	GetAll(ctx context.Context) ([]dto.RubricResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.RubricResponse, error)
	Create(ctx context.Context, req dto.CreateRubricRequest) (*dto.RubricResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateRubricRequest) (*dto.RubricResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type rubricService struct {
	repo repositories.RubricRepository
}

func NewRubricService(repo repositories.RubricRepository) RubricService {
	return &rubricService{repo: repo}
}

func (s *rubricService) GetAll(ctx context.Context) ([]dto.RubricResponse, error) {
	return nil, helper.NotImplemented("rubric.GetAll")
}

func (s *rubricService) GetByID(ctx context.Context, id uuid.UUID) (*dto.RubricResponse, error) {
	return nil, helper.NotImplemented("rubric.GetByID")
}

func (s *rubricService) Create(ctx context.Context, req dto.CreateRubricRequest) (*dto.RubricResponse, error) {
	// TODO: validasi min_score <= max_score dan tidak overlap dengan rentang lain.
	return nil, helper.NotImplemented("rubric.Create")
}

func (s *rubricService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateRubricRequest) (*dto.RubricResponse, error) {
	return nil, helper.NotImplemented("rubric.Update")
}

func (s *rubricService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("rubric.Delete")
}
