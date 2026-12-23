package services

import (
	"context"
	"errors"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	subjects, meta, err := s.repo.FindAll(ctx, query)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	result := make([]dto.SubjectResponse, 0, len(subjects))
	for i := range subjects {
		result = append(result, *helper.ToSubjectResponse(&subjects[i]))
	}

	return result, meta, nil
}

func (s *subjectService) GetByID(ctx context.Context, id uuid.UUID) (*dto.SubjectResponse, error) {
	subject, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Mata pelajaran tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToSubjectResponse(subject), nil
}

func (s *subjectService) Create(ctx context.Context, req dto.CreateSubjectRequest) (*dto.SubjectResponse, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return nil, helper.BadRequest("Kode mata pelajaran wajib diisi")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama mata pelajaran wajib diisi")
	}

	subject := &models.Subject{
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		IsActive:    true,
	}

	if err := s.repo.Create(ctx, subject); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Kode mata pelajaran sudah digunakan")
		}
		return nil, err
	}

	return helper.ToSubjectResponse(subject), nil
}

func (s *subjectService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateSubjectRequest) (*dto.SubjectResponse, error) {
	subject, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Mata pelajaran tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Code != "" {
		code := strings.TrimSpace(req.Code)
		if code == "" {
			return nil, helper.BadRequest("Kode mata pelajaran wajib diisi")
		}
		subject.Code = code
	}
	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama mata pelajaran wajib diisi")
		}
		subject.Name = name
	}
	if req.Description != "" {
		subject.Description = strings.TrimSpace(req.Description)
	}
	if req.IsActive != nil {
		subject.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, subject); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Kode mata pelajaran sudah digunakan")
		}
		return nil, err
	}

	return helper.ToSubjectResponse(subject), nil
}

func (s *subjectService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Mata pelajaran tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}
