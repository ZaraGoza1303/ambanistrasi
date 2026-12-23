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
	components, total, err := s.repo.FindAll(ctx, query)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	result := make([]dto.ComponentResponse, 0, len(components))
	for i := range components {
		result = append(result, *helper.ToComponentResponse(&components[i]))
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(query.Limit) - 1) / int64(query.Limit))
	}

	meta := dto.PaginationMeta{
		Page:       query.Page,
		Limit:      query.Limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return result, meta, nil
}

func (s *componentService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ComponentResponse, error) {
	component, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Komponen tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToComponentResponse(component), nil
}

func (s *componentService) Create(ctx context.Context, req dto.CreateComponentRequest) (*dto.ComponentResponse, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return nil, helper.BadRequest("Kode komponen wajib diisi")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama komponen wajib diisi")
	}

	category, err := parseComponentCategory(req.Category)
	if err != nil {
		return nil, err
	}

	scope, err := parseComponentScope(req.Scope)
	if err != nil {
		return nil, err
	}

	if req.Weight < 0 || req.Weight > 100 {
		return nil, helper.BadRequest("Bobot komponen harus antara 0 dan 100")
	}

	component := &models.Component{
		Code:        code,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Category:    category,
		Scope:       scope,
		Weight:      req.Weight,
		Order:       req.Order,
		IsRequired:  true,
		IsActive:    true,
	}
	if req.IsRequired != nil {
		component.IsRequired = *req.IsRequired
	}

	if err := s.repo.Create(ctx, component); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Kode komponen sudah digunakan")
		}
		return nil, err
	}

	return helper.ToComponentResponse(component), nil
}

func (s *componentService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateComponentRequest) (*dto.ComponentResponse, error) {
	component, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Komponen tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Code != "" {
		code := strings.TrimSpace(req.Code)
		if code == "" {
			return nil, helper.BadRequest("Kode komponen wajib diisi")
		}
		component.Code = code
	}
	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama komponen wajib diisi")
		}
		component.Name = name
	}
	if req.Description != "" {
		component.Description = strings.TrimSpace(req.Description)
	}
	if req.Category != "" {
		category, err := parseComponentCategory(req.Category)
		if err != nil {
			return nil, err
		}
		component.Category = category
	}
	if req.Weight != nil {
		if *req.Weight < 0 || *req.Weight > 100 {
			return nil, helper.BadRequest("Bobot komponen harus antara 0 dan 100")
		}
		component.Weight = *req.Weight
	}
	if req.Order != nil {
		component.Order = *req.Order
	}
	if req.IsRequired != nil {
		component.IsRequired = *req.IsRequired
	}
	if req.IsActive != nil {
		component.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, component); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Kode komponen sudah digunakan")
		}
		return nil, err
	}

	return helper.ToComponentResponse(component), nil
}

func (s *componentService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Komponen tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *componentService) Reorder(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return helper.BadRequest("Daftar komponen wajib diisi")
	}

	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			return helper.BadRequest("Daftar komponen berisi ID duplikat")
		}
		seen[id] = struct{}{}
	}

	if err := s.repo.Reorder(ctx, ids); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helper.NotFound("Komponen tidak ditemukan")
		}
		return err
	}

	return nil
}

func parseComponentCategory(raw string) (models.ComponentCategory, error) {
	category := models.ComponentCategory(strings.ToLower(strings.TrimSpace(raw)))
	switch category {
	case models.ComponentCategoryAdministration, models.ComponentCategorySupervision:
		return category, nil
	default:
		return "", helper.BadRequest("Kategori komponen harus administration atau supervision")
	}
}

func parseComponentScope(raw string) (models.ComponentScope, error) {
	scope := models.ComponentScope(strings.ToLower(strings.TrimSpace(raw)))
	switch scope {
	case models.ComponentScopePerGuru, models.ComponentScopePerMapel, models.ComponentScopePerKelas:
		return scope, nil
	case "":
		return models.ComponentScopePerKelas, nil
	default:
		return "", helper.BadRequest("Scope komponen harus per_guru, per_mapel, atau per_kelas")
	}
}
