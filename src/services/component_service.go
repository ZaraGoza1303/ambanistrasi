package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type ComponentService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ComponentResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.ComponentResponse, error)
	Create(ctx context.Context, req dto.CreateComponentRequest) (*dto.ComponentResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateComponentRequest) (*dto.ComponentResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Reorder(ctx context.Context, ids []uuid.UUID) error
}

type componentService struct {
	repo repositories.ComponentRepository
}

func NewComponentService(repo repositories.ComponentRepository) ComponentService {
	return &componentService{repo: repo}
}

func (s *componentService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ComponentResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("component.GetAll")
}

func (s *componentService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ComponentResponse, error) {
	return nil, helper.NotImplemented("component.GetByID")
}

func (s *componentService) Create(ctx context.Context, req dto.CreateComponentRequest) (*dto.ComponentResponse, error) {
	return nil, helper.NotImplemented("component.Create")
}

func (s *componentService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateComponentRequest) (*dto.ComponentResponse, error) {
	return nil, helper.NotImplemented("component.Update")
}

func (s *componentService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("component.Delete")
}

func (s *componentService) Reorder(ctx context.Context, ids []uuid.UUID) error {
	return helper.NotImplemented("component.Reorder")
}
