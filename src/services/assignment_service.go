package services

import (
	"context"
	"errors"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	repo          repositories.AssignmentRepository
	userRepo      repositories.UserRepository
	subjectRepo   repositories.SubjectRepository
	classroomRepo repositories.ClassroomRepository
	academicRepo  repositories.AcademicYearRepository
	componentRepo repositories.ComponentRepository
}

func NewAssignmentService(
	repo repositories.AssignmentRepository,
	userRepo repositories.UserRepository,
	subjectRepo repositories.SubjectRepository,
	classroomRepo repositories.ClassroomRepository,
	academicRepo repositories.AcademicYearRepository,
	componentRepo repositories.ComponentRepository,
) AssignmentService {
	return &assignmentService{
		repo:          repo,
		userRepo:      userRepo,
		subjectRepo:   subjectRepo,
		classroomRepo: classroomRepo,
		academicRepo:  academicRepo,
		componentRepo: componentRepo,
	}
}

func (s *assignmentService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.AssignmentResponse, dto.PaginationMeta, error) {
	assignments, total, err := s.repo.FindAll(ctx, query)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	result := make([]dto.AssignmentResponse, 0, len(assignments))
	for i := range assignments {
		result = append(result, *helper.ToAssignmentResponse(&assignments[i]))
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

func (s *assignmentService) GetByID(ctx context.Context, id uuid.UUID) (*dto.AssignmentResponse, error) {
	assignment, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Penugasan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToAssignmentResponse(assignment), nil
}

func (s *assignmentService) GetByTeacher(ctx context.Context, teacherID uuid.UUID) ([]dto.AssignmentResponse, error) {
	assignments, err := s.repo.FindByTeacher(ctx, teacherID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.AssignmentResponse, 0, len(assignments))
	for i := range assignments {
		result = append(result, *helper.ToAssignmentResponse(&assignments[i]))
	}

	return result, nil
}

func (s *assignmentService) Create(ctx context.Context, req dto.CreateAssignmentRequest) (*dto.AssignmentResponse, error) {
	if err := s.ensureAcademicYear(ctx, req.AcademicYearID); err != nil {
		return nil, err
	}
	if err := s.ensureTeacher(ctx, req.TeacherID); err != nil {
		return nil, err
	}
	if err := s.ensureSubject(ctx, req.SubjectID); err != nil {
		return nil, err
	}
	if err := s.ensureClassroom(ctx, req.ClassroomID); err != nil {
		return nil, err
	}

	componentIDs, err := s.activeAdministrationComponents(ctx)
	if err != nil {
		return nil, err
	}

	assignment := &models.TeachingAssignment{
		Base:           models.Base{ID: uuid.New()},
		AcademicYearID: req.AcademicYearID,
		TeacherID:      req.TeacherID,
		SubjectID:      req.SubjectID,
		ClassroomID:    req.ClassroomID,
		Status:         models.AssignmentActive,
	}

	slots := buildAdministrationSlots(assignment, componentIDs)

	if err := s.repo.CreateWithChecklist(ctx, assignment, slots); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Penugasan untuk tahun ajaran, guru, mata pelajaran, dan kelas ini sudah ada")
		}
		return nil, err
	}

	return helper.ToAssignmentResponse(assignment), nil
}

func (s *assignmentService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateAssignmentRequest) (*dto.AssignmentResponse, error) {
	assignment, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("Penugasan tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.AcademicYearID != uuid.Nil {
		if err := s.ensureAcademicYear(ctx, req.AcademicYearID); err != nil {
			return nil, err
		}
		assignment.AcademicYearID = req.AcademicYearID
	}
	if req.TeacherID != uuid.Nil {
		if err := s.ensureTeacher(ctx, req.TeacherID); err != nil {
			return nil, err
		}
		assignment.TeacherID = req.TeacherID
	}
	if req.SubjectID != uuid.Nil {
		if err := s.ensureSubject(ctx, req.SubjectID); err != nil {
			return nil, err
		}
		assignment.SubjectID = req.SubjectID
	}
	if req.ClassroomID != uuid.Nil {
		if err := s.ensureClassroom(ctx, req.ClassroomID); err != nil {
			return nil, err
		}
		assignment.ClassroomID = req.ClassroomID
	}
	if req.Status != "" {
		status := models.AssignmentStatus(req.Status)
		if status != models.AssignmentActive && status != models.AssignmentInactive {
			return nil, helper.BadRequest("Status penugasan harus active atau inactive")
		}
		assignment.Status = status
	}

	if err := s.repo.Update(ctx, assignment); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Penugasan untuk tahun ajaran, guru, mata pelajaran, dan kelas ini sudah ada")
		}
		return nil, err
	}

	return helper.ToAssignmentResponse(assignment), nil
}

func (s *assignmentService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Penugasan tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

// activeAdministrationComponents mengambil komponen aktif untuk checklist administrasi.
func (s *assignmentService) activeAdministrationComponents(ctx context.Context) ([]models.Component, error) {
	components, err := s.componentRepo.FindActive(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]models.Component, 0, len(components))
	for _, component := range components {
		if component.IsActive && component.Category == models.ComponentCategoryAdministration {
			result = append(result, component)
		}
	}

	return result, nil
}

// buildAdministrationSlots membuat slot checklist sesuai scope tiap komponen.
func buildAdministrationSlots(assignment *models.TeachingAssignment, components []models.Component) []models.Administration {
	slots := make([]models.Administration, 0, len(components))

	for _, component := range components {
		slot := models.Administration{
			AcademicYearID: assignment.AcademicYearID,
			TeacherID:      assignment.TeacherID,
			ComponentID:    component.ID,
			Status:         models.AdministrationDraft,
		}

		subjectID := assignment.SubjectID
		switch component.Scope {
		case models.ComponentScopePerGuru:
			// Satu slot per guru per tahun ajaran.
		case models.ComponentScopePerMapel:
			slot.SubjectID = &subjectID
		default:
			assignmentID := assignment.ID
			slot.AssignmentID = &assignmentID
			slot.SubjectID = &subjectID
		}

		slots = append(slots, slot)
	}

	return slots
}

func (s *assignmentService) ensureAcademicYear(ctx context.Context, id uuid.UUID) error {
	if _, err := s.academicRepo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Tahun ajaran tidak ditemukan")
	} else if err != nil {
		return err
	}

	return nil
}

func (s *assignmentService) ensureTeacher(ctx context.Context, id uuid.UUID) error {
	if _, err := s.userRepo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Guru tidak ditemukan")
	} else if err != nil {
		return err
	}

	return nil
}

func (s *assignmentService) ensureSubject(ctx context.Context, id uuid.UUID) error {
	if _, err := s.subjectRepo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Mata pelajaran tidak ditemukan")
	} else if err != nil {
		return err
	}

	return nil
}

func (s *assignmentService) ensureClassroom(ctx context.Context, id uuid.UUID) error {
	if _, err := s.classroomRepo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("Kelas tidak ditemukan")
	} else if err != nil {
		return err
	}

	return nil
}
