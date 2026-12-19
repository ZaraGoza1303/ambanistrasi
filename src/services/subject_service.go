package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type SubjectService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.SubjectResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.SubjectResponse, error)
	Create(ctx context.Context, req dto.CreateSubjectRequest) (*dto.SubjectResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateSubjectRequest) (*dto.SubjectResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type subjectService struct {
	repo repositories.SubjectRepository
}

func NewSubjectService(repo repositories.SubjectRepository) SubjectService {
	return &subjectService{repo: repo}
}

func (s *subjectService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.SubjectResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("subject.GetAll")
}

func (s *subjectService) GetByID(ctx context.Context, id uuid.UUID) (*dto.SubjectResponse, error) {
	return nil, helper.NotImplemented("subject.GetByID")
}

func (s *subjectService) Create(ctx context.Context, req dto.CreateSubjectRequest) (*dto.SubjectResponse, error) {
	return nil, helper.NotImplemented("subject.Create")
}

func (s *subjectService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateSubjectRequest) (*dto.SubjectResponse, error) {
	return nil, helper.NotImplemented("subject.Update")
}

func (s *subjectService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("subject.Delete")
}
