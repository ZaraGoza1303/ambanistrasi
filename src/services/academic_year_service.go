package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type AcademicYearService interface {
	GetAll(ctx context.Context) ([]dto.AcademicYearResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.AcademicYearResponse, error)
	Create(ctx context.Context, req dto.CreateAcademicYearRequest) (*dto.AcademicYearResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateAcademicYearRequest) (*dto.AcademicYearResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	SetActive(ctx context.Context, id uuid.UUID) error
}

type academicYearService struct {
	repo repositories.AcademicYearRepository
}

func NewAcademicYearService(repo repositories.AcademicYearRepository) AcademicYearService {
	return &academicYearService{repo: repo}
}

func (s *academicYearService) GetAll(ctx context.Context) ([]dto.AcademicYearResponse, error) {
	return nil, helper.NotImplemented("academic_year.GetAll")
}

func (s *academicYearService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AcademicYearResponse, error) {
	return nil, helper.NotImplemented("academic_year.GetByID")
}

func (s *academicYearService) Create(ctx context.Context, req dto.CreateAcademicYearRequest) (*dto.AcademicYearResponse, error) {
	// TODO: parse tanggal dan validasi end > start.
	return nil, helper.NotImplemented("academic_year.Create")
}

func (s *academicYearService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateAcademicYearRequest) (*dto.AcademicYearResponse, error) {
	return nil, helper.NotImplemented("academic_year.Update")
}

func (s *academicYearService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("academic_year.Delete")
}

func (s *academicYearService) SetActive(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("academic_year.SetActive")
}
