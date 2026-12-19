package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type AssignmentService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.AssignmentResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.AssignmentResponse, error)
	GetByTeacher(ctx context.Context, teacherID uuid.UUID) ([]dto.AssignmentResponse, error)
	Create(ctx context.Context, req dto.CreateAssignmentRequest) (*dto.AssignmentResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateAssignmentRequest) (*dto.AssignmentResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type assignmentService struct {
	repo repositories.AssignmentRepository
}

func NewAssignmentService(repo repositories.AssignmentRepository) AssignmentService {
	return &assignmentService{repo: repo}
}

func (s *assignmentService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.AssignmentResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("assignment.GetAll")
}

func (s *assignmentService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AssignmentResponse, error) {
	return nil, helper.NotImplemented("assignment.GetByID")
}

func (s *assignmentService) GetByTeacher(ctx context.Context, teacherID uuid.UUID) ([]dto.AssignmentResponse, error) {
	return nil, helper.NotImplemented("assignment.GetByTeacher")
}

func (s *assignmentService) Create(ctx context.Context, req dto.CreateAssignmentRequest) (*dto.AssignmentResponse, error) {
	return nil, helper.NotImplemented("assignment.Create")
}

func (s *assignmentService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateAssignmentRequest) (*dto.AssignmentResponse, error) {
	return nil, helper.NotImplemented("assignment.Update")
}

func (s *assignmentService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("assignment.Delete")
}
