package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type AdministrationService interface {
	GetByAssignment(ctx context.Context, assignmentID uuid.UUID) ([]dto.AdministrationResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.AdministrationResponse, error)
	Submit(ctx context.Context, req dto.SubmitAdministrationRequest) (*dto.AdministrationResponse, error)
	Review(ctx context.Context, id uuid.UUID, reviewerID uuid.UUID, req dto.ReviewAdministrationRequest) (*dto.AdministrationResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type administrationService struct {
	repo repositories.AdministrationRepository
}

func NewAdministrationService(repo repositories.AdministrationRepository) AdministrationService {
	return &administrationService{repo: repo}
}

func (s *administrationService) GetByAssignment(ctx context.Context, assignmentID uuid.UUID) ([]dto.AdministrationResponse, error) {
	// TODO: ambil checklist per assignment.
	return nil, helper.NotImplemented("administration.GetByAssignment")
}

func (s *administrationService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AdministrationResponse, error) {
	return nil, helper.NotImplemented("administration.GetByID")
}

func (s *administrationService) Submit(ctx context.Context, req dto.SubmitAdministrationRequest) (*dto.AdministrationResponse, error) {
	// TODO: upsert dan naikkan version saat revisi.
	return nil, helper.NotImplemented("administration.Submit")
}

func (s *administrationService) Review(ctx context.Context, id uuid.UUID, reviewerID uuid.UUID, req dto.ReviewAdministrationRequest) (*dto.AdministrationResponse, error) {
	// TODO: set status review, reviewed_by, reviewed_at.
	return nil, helper.NotImplemented("administration.Review")
}

func (s *administrationService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("administration.Delete")
}
