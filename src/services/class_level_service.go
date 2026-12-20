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

type ClassLevelService interface {
	GetAll(ctx context.Context) ([]dto.ClassLevelResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassLevelResponse, error)
	Create(ctx context.Context, req dto.CreateClassLevelRequest) (*dto.ClassLevelResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassLevelRequest) (*dto.ClassLevelResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type classLevelService struct {
	repo repositories.ClassLevelRepository
}

func NewClassLevelService(repo repositories.ClassLevelRepository) ClassLevelService {
	return &classLevelService{repo: repo}
}

func (s *classLevelService) GetAll(ctx context.Context) ([]dto.ClassLevelResponse, error) {
	levels, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.ClassLevelResponse, 0, len(levels))
	for i := range levels {
		result = append(result, toClassLevelResponse(&levels[i]))
	}

	return result, nil
}

func (s *classLevelService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassLevelResponse, error) {
	level, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if level == nil {
		return nil, helper.NotFound("Tingkatan kelas tidak ditemukan")
	}

	res := toClassLevelResponse(level)
	return &res, nil
}

func (s *classLevelService) Create(ctx context.Context, req dto.CreateClassLevelRequest) (*dto.ClassLevelResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama tingkatan kelas wajib diisi")
	}

	level := &models.ClassLevel{
		Name:     name,
		Order:    req.Order,
		IsActive: true,
	}
	if req.IsActive != nil {
		level.IsActive = *req.IsActive
	}

	if err := s.repo.Create(ctx, level); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Nama tingkatan kelas sudah digunakan")
		}
		return nil, err
	}

	res := toClassLevelResponse(level)
	return &res, nil
}

func (s *classLevelService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassLevelRequest) (*dto.ClassLevelResponse, error) {
	level, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if level == nil {
		return nil, helper.NotFound("Tingkatan kelas tidak ditemukan")
	}

	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama tingkatan kelas wajib diisi")
		}
		level.Name = name
	}
	if req.Order != nil {
		level.Order = *req.Order
	}
	if req.IsActive != nil {
		level.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, level); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Nama tingkatan kelas sudah digunakan")
		}
		return nil, err
	}

	res := toClassLevelResponse(level)
	return &res, nil
}

func (s *classLevelService) Delete(ctx context.Context, id uuid.UUID) error {
	level, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if level == nil {
		return helper.NotFound("Tingkatan kelas tidak ditemukan")
	}

	usedBy, err := s.repo.CountClassrooms(ctx, id)
	if err != nil {
		return err
	}
	if usedBy > 0 {
		return helper.Conflict("Tingkatan kelas masih digunakan oleh kelas")
	}

	return s.repo.Delete(ctx, id)
}

func toClassLevelResponse(level *models.ClassLevel) dto.ClassLevelResponse {
	return dto.ClassLevelResponse{
		ID:        level.ID,
		Name:      level.Name,
		Order:     level.Order,
		IsActive:  level.IsActive,
		CreatedAt: level.CreatedAt,
		UpdatedAt: level.UpdatedAt,
	}
}
