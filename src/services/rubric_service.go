package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	rubrics, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.RubricResponse, 0, len(rubrics))
	for i := range rubrics {
		result = append(result, *helper.ToRubricResponse(&rubrics[i]))
	}

	return result, nil
}

func (s *rubricService) GetByID(ctx context.Context, id uuid.UUID) (*dto.RubricResponse, error) {
	rubric, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Rubrik tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToRubricResponse(rubric), nil
}

func (s *rubricService) Create(ctx context.Context, req dto.CreateRubricRequest) (*dto.RubricResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama rubrik wajib diisi")
	}

	predicate := strings.TrimSpace(req.Predicate)
	if predicate == "" {
		return nil, helper.BadRequest("Predikat wajib diisi")
	}

	if req.MinScore == nil || req.MaxScore == nil {
		return nil, helper.BadRequest("Batas skor minimal dan maksimal wajib diisi")
	}

	minScore := *req.MinScore
	maxScore := *req.MaxScore
	if minScore >= maxScore {
		return nil, helper.BadRequest("Skor minimal harus lebih kecil dari skor maksimal")
	}

	if err := s.validateOverlap(ctx, uuid.Nil, minScore, maxScore, true); err != nil {
		return nil, err
	}

	rubric := &models.Rubric{
		Name:        name,
		MinScore:    minScore,
		MaxScore:    maxScore,
		Predicate:   predicate,
		Description: strings.TrimSpace(req.Description),
		Order:       req.Order,
		IsActive:    true,
	}

	if err := s.repo.Create(ctx, rubric); err != nil {
		return nil, err
	}

	return helper.ToRubricResponse(rubric), nil
}

func (s *rubricService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateRubricRequest) (*dto.RubricResponse, error) {
	rubric, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Rubrik tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama rubrik wajib diisi")
		}
		rubric.Name = name
	}
	if req.Predicate != "" {
		predicate := strings.TrimSpace(req.Predicate)
		if predicate == "" {
			return nil, helper.BadRequest("Predikat wajib diisi")
		}
		rubric.Predicate = predicate
	}
	if req.MinScore != nil {
		rubric.MinScore = *req.MinScore
	}
	if req.MaxScore != nil {
		rubric.MaxScore = *req.MaxScore
	}
	if req.Description != "" {
		rubric.Description = strings.TrimSpace(req.Description)
	}
	if req.Order != 0 {
		rubric.Order = req.Order
	}
	if req.IsActive != nil {
		rubric.IsActive = *req.IsActive
	}

	if rubric.MinScore >= rubric.MaxScore {
		return nil, helper.BadRequest("Skor minimal harus lebih kecil dari skor maksimal")
	}

	if err := s.validateOverlap(ctx, rubric.ID, rubric.MinScore, rubric.MaxScore, rubric.IsActive); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ctx, rubric); err != nil {
		return nil, err
	}

	return helper.ToRubricResponse(rubric), nil
}

func (s *rubricService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Rubrik tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

// validateOverlap memastikan rentang skor tidak tumpang tindih dengan rubrik aktif lain.
func (s *rubricService) validateOverlap(ctx context.Context, excludeID uuid.UUID, minScore, maxScore float64, isActive bool) error {
	if !isActive {
		return nil
	}

	rubrics, err := s.repo.FindAll(ctx)
	if err != nil {
		return err
	}

	for _, rubric := range rubrics {
		if rubric.ID == excludeID || !rubric.IsActive {
			continue
		}

		if minScore <= rubric.MaxScore && maxScore >= rubric.MinScore {
			return helper.Conflict(fmt.Sprintf("Rentang skor tumpang tindih dengan predikat %s", rubric.Predicate))
		}
	}

	return nil
}
