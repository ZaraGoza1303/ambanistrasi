package services

import (
	"context"
	"testing"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fakeAssignmentRepository struct {
	repositories.AssignmentRepository
	created      *models.TeachingAssignment
	createdSlots []models.Administration
	createErr    error
}

func (f *fakeAssignmentRepository) CreateWithChecklist(ctx context.Context, assignment *models.TeachingAssignment, slots []models.Administration) error {
	if f.createErr != nil {
		return f.createErr
	}

	f.created = assignment
	f.createdSlots = slots

	return nil
}

type fakeAssignmentUserRepo struct {
	repositories.UserRepository
	exists bool
}

func (f *fakeAssignmentUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	if !f.exists {
		return nil, gorm.ErrRecordNotFound
	}

	return &models.User{Base: models.Base{ID: id}}, nil
}

type fakeAssignmentSubjectRepo struct {
	repositories.SubjectRepository
}

func (f *fakeAssignmentSubjectRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Subject, error) {
	return &models.Subject{Base: models.Base{ID: id}}, nil
}

type fakeAssignmentClassroomRepo struct {
	repositories.ClassroomRepository
}

func (f *fakeAssignmentClassroomRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Classroom, error) {
	return &models.Classroom{Base: models.Base{ID: id}}, nil
}

type fakeAssignmentAcademicRepo struct {
	repositories.AcademicYearRepository
}

func (f *fakeAssignmentAcademicRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.AcademicYear, error) {
	return &models.AcademicYear{Base: models.Base{ID: id}}, nil
}

type fakeAssignmentComponentRepo struct {
	repositories.ComponentRepository
	components []models.Component
}

func (f *fakeAssignmentComponentRepo) FindActive(ctx context.Context) ([]models.Component, error) {
	return f.components, nil
}

func newAssignmentServiceForTest(repo repositories.AssignmentRepository, components []models.Component, teacherExists bool) AssignmentService {
	return NewAssignmentService(
		repo,
		&fakeAssignmentUserRepo{exists: teacherExists},
		&fakeAssignmentSubjectRepo{},
		&fakeAssignmentClassroomRepo{},
		&fakeAssignmentAcademicRepo{},
		&fakeAssignmentComponentRepo{components: components},
	)
}

func TestAssignmentCreateBuildsChecklistByComponentScope(t *testing.T) {
	perGuru := models.Component{
		Base:     models.Base{ID: uuid.New()},
		Code:     "KALDIK",
		Category: models.ComponentCategoryAdministration,
		Scope:    models.ComponentScopePerGuru,
		IsActive: true,
	}
	perMapel := models.Component{
		Base:     models.Base{ID: uuid.New()},
		Code:     "PROTA",
		Category: models.ComponentCategoryAdministration,
		Scope:    models.ComponentScopePerMapel,
		IsActive: true,
	}
	perKelas := models.Component{
		Base:     models.Base{ID: uuid.New()},
		Code:     "AGENDA",
		Category: models.ComponentCategoryAdministration,
		Scope:    models.ComponentScopePerKelas,
		IsActive: true,
	}
	inactive := models.Component{
		Base:     models.Base{ID: uuid.New()},
		Code:     "ADM-OFF",
		Category: models.ComponentCategoryAdministration,
		Scope:    models.ComponentScopePerGuru,
		IsActive: false,
	}
	supervision := models.Component{
		Base:     models.Base{ID: uuid.New()},
		Code:     "SUP-01",
		Category: models.ComponentCategorySupervision,
		Scope:    models.ComponentScopePerGuru,
		IsActive: true,
	}

	repo := &fakeAssignmentRepository{}
	svc := newAssignmentServiceForTest(repo, []models.Component{perGuru, perMapel, perKelas, inactive, supervision}, true)

	academicYearID := uuid.New()
	teacherID := uuid.New()
	subjectID := uuid.New()

	res, err := svc.Create(context.Background(), dto.CreateAssignmentRequest{
		AcademicYearID: academicYearID,
		TeacherID:      teacherID,
		SubjectID:      subjectID,
		ClassroomID:    uuid.New(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(repo.createdSlots) != 3 {
		t.Fatalf("expected 3 slot (satu per scope), dapat %d", len(repo.createdSlots))
	}

	slots := make(map[uuid.UUID]models.Administration, len(repo.createdSlots))
	for _, slot := range repo.createdSlots {
		slots[slot.ComponentID] = slot
	}

	guruSlot, ok := slots[perGuru.ID]
	if !ok {
		t.Fatal("slot per_guru tidak dibuat")
	}
	if guruSlot.AssignmentID != nil || guruSlot.SubjectID != nil {
		t.Fatalf("slot per_guru tidak boleh terikat assignment/mapel: %+v", guruSlot)
	}
	if guruSlot.AcademicYearID != academicYearID || guruSlot.TeacherID != teacherID {
		t.Fatalf("slot per_guru harus memakai tahun ajaran & guru dari assignment: %+v", guruSlot)
	}

	mapelSlot, ok := slots[perMapel.ID]
	if !ok {
		t.Fatal("slot per_mapel tidak dibuat")
	}
	if mapelSlot.AssignmentID != nil || mapelSlot.SubjectID == nil || *mapelSlot.SubjectID != subjectID {
		t.Fatalf("slot per_mapel harus terikat mapel tanpa assignment: %+v", mapelSlot)
	}

	kelasSlot, ok := slots[perKelas.ID]
	if !ok {
		t.Fatal("slot per_kelas tidak dibuat")
	}
	if kelasSlot.AssignmentID == nil || *kelasSlot.AssignmentID != res.ID {
		t.Fatalf("slot per_kelas harus terikat assignment: %+v", kelasSlot)
	}

	if _, ok := slots[inactive.ID]; ok {
		t.Fatal("komponen nonaktif tidak boleh dibuatkan slot")
	}
	if _, ok := slots[supervision.ID]; ok {
		t.Fatal("komponen supervisi tidak boleh masuk checklist administrasi")
	}

	if res.Status != string(models.AssignmentActive) {
		t.Fatalf("status penugasan harus active, dapat: %s", res.Status)
	}
}

func TestAssignmentCreateRejectsMissingTeacher(t *testing.T) {
	repo := &fakeAssignmentRepository{}
	svc := newAssignmentServiceForTest(repo, nil, false)

	if _, err := svc.Create(context.Background(), dto.CreateAssignmentRequest{
		AcademicYearID: uuid.New(),
		TeacherID:      uuid.New(),
		SubjectID:      uuid.New(),
		ClassroomID:    uuid.New(),
	}); err == nil {
		t.Fatal("expected error saat guru tidak ditemukan")
	}

	if repo.created != nil {
		t.Fatal("penugasan tidak boleh dibuat saat validasi gagal")
	}
}
