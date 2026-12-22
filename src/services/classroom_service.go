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

type ClassroomService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ClassroomResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassroomResponse, error)
	Create(ctx context.Context, req dto.CreateClassroomRequest) (*dto.ClassroomResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassroomRequest) (*dto.ClassroomResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type classroomService struct {
	repo           repositories.ClassroomRepository
	classLevelRepo repositories.ClassLevelRepository
	userRepo       repositories.UserRepository
}

func NewClassroomService(
	repo repositories.ClassroomRepository,
	classLevelRepo repositories.ClassLevelRepository,
	userRepo repositories.UserRepository,
) ClassroomService {
	return &classroomService{
		repo:           repo,
		classLevelRepo: classLevelRepo,
		userRepo:       userRepo,
	}
}

func (s *classroomService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.ClassroomResponse, dto.PaginationMeta, error) {
	classrooms, meta, err := s.repo.FindAll(ctx, query)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	result := make([]dto.ClassroomResponse, 0, len(classrooms))
	for i := range classrooms {
		result = append(result, *helper.ToClassroomResponse(&classrooms[i]))
	}

	return result, meta, nil
}

func (s *classroomService) GetByID(ctx context.Context, id uuid.UUID) (*dto.ClassroomResponse, error) {
	classroom, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Kelas tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToClassroomResponse(classroom), nil
}

func (s *classroomService) Create(ctx context.Context, req dto.CreateClassroomRequest) (*dto.ClassroomResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama kelas wajib diisi")
	}

	classLevel, err := s.findClassLevel(ctx, req.ClassLevelID)
	if err != nil {
		return nil, err
	}

	if err := s.validateHomeroomTeacher(ctx, req.HomeroomTeacherID); err != nil {
		return nil, err
	}

	classroom := &models.Classroom{
		Name:              name,
		ClassLevelID:      classLevel.ID,
		Major:             strings.TrimSpace(req.Major),
		HomeroomTeacherID: req.HomeroomTeacherID,
		IsActive:          true,
	}

	if err := s.repo.Create(ctx, classroom); err != nil {
		return nil, err
	}

	classroom.ClassLevel = *classLevel
	return helper.ToClassroomResponse(classroom), nil
}

func (s *classroomService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateClassroomRequest) (*dto.ClassroomResponse, error) {
	classroom, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Kelas tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		name := strings.TrimSpace(req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama kelas wajib diisi")
		}
		classroom.Name = name
	}
	if req.ClassLevelID != nil {
		classLevel, err := s.findClassLevel(ctx, *req.ClassLevelID)
		if err != nil {
			return nil, err
		}
		classroom.ClassLevelID = classLevel.ID
		classroom.ClassLevel = *classLevel
	}
	if req.Major != "" {
		classroom.Major = strings.TrimSpace(req.Major)
	}
	if req.HomeroomTeacherID != nil {
		if err := s.validateHomeroomTeacher(ctx, req.HomeroomTeacherID); err != nil {
			return nil, err
		}
		classroom.HomeroomTeacherID = req.HomeroomTeacherID
	}
	if req.IsActive != nil {
		classroom.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, classroom); err != nil {
		return nil, err
	}

	return helper.ToClassroomResponse(classroom), nil
}

func (s *classroomService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Kelas tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *classroomService) findClassLevel(ctx context.Context, id uuid.UUID) (*models.ClassLevel, error) {
	classLevel, err := s.classLevelRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if classLevel == nil {
		return nil, helper.BadRequest("Tingkatan kelas tidak ditemukan")
	}

	return classLevel, nil
}

func (s *classroomService) validateHomeroomTeacher(ctx context.Context, teacherID *uuid.UUID) error {
	if teacherID == nil {
		return nil
	}

	_, err := s.userRepo.FindByID(ctx, *teacherID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.BadRequest("Guru wali kelas tidak ditemukan")
	}
	if err != nil {
		return err
	}

	return nil
}
