package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const academicYearDateLayout = "2006-01-02"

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
	years, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.AcademicYearResponse, 0, len(years))
	for i := range years {
		result = append(result, *helper.ToAcademicYearResponse(&years[i]))
	}

	return result, nil
}

func (s *academicYearService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AcademicYearResponse, error) {
	year, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Tahun ajaran tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToAcademicYearResponse(year), nil
}

func (s *academicYearService) Create(ctx context.Context, req dto.CreateAcademicYearRequest) (*dto.AcademicYearResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama tahun ajaran wajib diisi")
	}

	semester, err := parseSemester(req.Semester)
	if err != nil {
		return nil, err
	}

	startDate, err := parseAcademicDate(req.StartDate, "Tanggal mulai")
	if err != nil {
		return nil, err
	}

	endDate, err := parseAcademicDate(req.EndDate, "Tanggal selesai")
	if err != nil {
		return nil, err
	}

	if !endDate.After(startDate) {
		return nil, helper.BadRequest("Tanggal selesai harus setelah tanggal mulai")
	}

	year := &models.AcademicYear{
		Name:      name,
		Semester:  semester,
		StartDate: startDate,
		EndDate:   endDate,
		IsActive:  false,
	}

	if err := s.repo.Create(ctx, year); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Tahun ajaran dan semester sudah ada")
		}
		return nil, err
	}

	return helper.ToAcademicYearResponse(year), nil
}

func (s *academicYearService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateAcademicYearRequest) (*dto.AcademicYearResponse, error) {
	year, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Tahun ajaran tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama tahun ajaran wajib diisi")
		}
		year.Name = name
	}

	if req.Semester != "" {
		semester, err := parseSemester(req.Semester)
		if err != nil {
			return nil, err
		}
		year.Semester = semester
	}

	startDate := year.StartDate
	if req.StartDate != "" {
		startDate, err = parseAcademicDate(req.StartDate, "Tanggal mulai")
		if err != nil {
			return nil, err
		}
	}

	endDate := year.EndDate
	if req.EndDate != "" {
		endDate, err = parseAcademicDate(req.EndDate, "Tanggal selesai")
		if err != nil {
			return nil, err
		}
	}

	if !endDate.After(startDate) {
		return nil, helper.BadRequest("Tanggal selesai harus setelah tanggal mulai")
	}
	year.StartDate = startDate
	year.EndDate = endDate

	if err := s.repo.Update(ctx, year); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Tahun ajaran dan semester sudah ada")
		}
		return nil, err
	}

	return helper.ToAcademicYearResponse(year), nil
}

func (s *academicYearService) Delete(ctx context.Context, id uuid.UUID) error {
	year, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Tahun ajaran tidak ditemukan")
	}
	if err != nil {
		return err
	}

	if year.IsActive {
		return helper.Conflict("Tahun ajaran aktif tidak dapat dihapus")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *academicYearService) SetActive(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Tahun ajaran tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.SetActive(ctx, id); err != nil {
		return err
	}

	return nil
}

func parseSemester(raw string) (models.Semester, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(models.SemesterGanjil):
		return models.SemesterGanjil, nil
	case string(models.SemesterGenap):
		return models.SemesterGenap, nil
	default:
		return "", helper.BadRequest("Semester harus ganjil atau genap")
	}
}

func parseAcademicDate(raw, label string) (time.Time, error) {
	date, err := time.Parse(academicYearDateLayout, strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, helper.BadRequest(label + " tidak valid, gunakan format YYYY-MM-DD")
	}

	return date, nil
}
