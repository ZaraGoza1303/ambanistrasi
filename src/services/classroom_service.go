package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type ClassroomService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ClassroomResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassroomResponse, error)
	Create(ctx context.Context, req dto.CreateClassroomRequest) (*dto.ClassroomResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassroomRequest) (*dto.ClassroomResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type classroomService struct {
	repo repositories.ClassroomRepository
}

func NewClassroomService(repo repositories.ClassroomRepository) ClassroomService {
	return &classroomService{repo: repo}
}

func (s *classroomService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ClassroomResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("classroom.GetAll")
}

func (s *classroomService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassroomResponse, error) {
	return nil, helper.NotImplemented("classroom.GetByID")
}

func (s *classroomService) Create(ctx context.Context, req dto.CreateClassroomRequest) (*dto.ClassroomResponse, error) {
	return nil, helper.NotImplemented("classroom.Create")
}

func (s *classroomService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassroomRequest) (*dto.ClassroomResponse, error) {
	return nil, helper.NotImplemented("classroom.Update")
}

func (s *classroomService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("classroom.Delete")
}
