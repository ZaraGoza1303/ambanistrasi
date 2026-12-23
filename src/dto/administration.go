package dto

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Teaching Assignment ----------

type AssignmentResponse struct {
	ID             uuid.UUID `json:"id"`
	AcademicYearID uuid.UUID `json:"academic_year_id"`
	TeacherID      uuid.UUID `json:"teacher_id"`
	SubjectID      uuid.UUID `json:"subject_id"`
	ClassroomID    uuid.UUID `json:"classroom_id"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateAssignmentRequest struct {
	AcademicYearID uuid.UUID `json:"academic_year_id" binding:"required"`
	TeacherID      uuid.UUID `json:"teacher_id" binding:"required"`
	SubjectID      uuid.UUID `json:"subject_id" binding:"required"`
	ClassroomID    uuid.UUID `json:"classroom_id" binding:"required"`
}

type UpdateAssignmentRequest struct {
	AcademicYearID uuid.UUID `json:"academic_year_id" binding:"omitempty"`
	TeacherID      uuid.UUID `json:"teacher_id" binding:"omitempty"`
	SubjectID      uuid.UUID `json:"subject_id" binding:"omitempty"`
	ClassroomID    uuid.UUID `json:"classroom_id" binding:"omitempty"`
	Status         string    `json:"status" binding:"omitempty,oneof=active inactive"`
}

// ---------- Component (master komponen administrasi) ----------

type ComponentResponse struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Scope       string    `json:"scope"`
	Weight      float64   `json:"weight"`
	Order       int       `json:"order"`
	IsRequired  bool      `json:"is_required"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateComponentRequest struct {
	Code        string  `json:"code" binding:"required,max=50"`
	Name        string  `json:"name" binding:"required,max=150"`
	Description string  `json:"description" binding:"omitempty,max=1000"`
	Category    string  `json:"category" binding:"required,oneof=administration supervision"`
	Scope       string  `json:"scope" binding:"omitempty,oneof=per_guru per_mapel per_kelas"`
	Weight      float64 `json:"weight" binding:"omitempty,gte=0"`
	Order       int     `json:"order" binding:"omitempty,gte=0"`
	IsRequired  *bool   `json:"is_required"`
}

type UpdateComponentRequest struct {
	Code        string   `json:"code" binding:"omitempty,max=50"`
	Name        string   `json:"name" binding:"omitempty,max=150"`
	Description string   `json:"description" binding:"omitempty,max=1000"`
	Category    string   `json:"category" binding:"omitempty,oneof=administration supervision"`
	Weight      *float64 `json:"weight" binding:"omitempty,gte=0"`
	Order       *int     `json:"order" binding:"omitempty,gte=0"`
	IsRequired  *bool    `json:"is_required"`
	IsActive    *bool    `json:"is_active"`
}

type ReorderComponentRequest struct {
	IDs []uuid.UUID `json:"ids" binding:"required,min=1,dive,required"`
}

// ---------- Rubric (master rentang predikat) ----------

type RubricResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	MinScore    float64   `json:"min_score"`
	MaxScore    float64   `json:"max_score"`
	Predicate   string    `json:"predicate"`
	Description string    `json:"description"`
	Order       int       `json:"order"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateRubricRequest struct {
	Name        string   `json:"name" binding:"required,max=100"`
	MinScore    *float64 `json:"min_score" binding:"required,gte=0,lte=100"`
	MaxScore    *float64 `json:"max_score" binding:"required,gte=0,lte=100"`
	Predicate   string   `json:"predicate" binding:"required,max=20"`
	Description string   `json:"description" binding:"omitempty,max=1000"`
	Order       int      `json:"order" binding:"omitempty,gte=0"`
}

type UpdateRubricRequest struct {
	Name        string   `json:"name" binding:"omitempty,max=100"`
	MinScore    *float64 `json:"min_score" binding:"omitempty,gte=0,lte=100"`
	MaxScore    *float64 `json:"max_score" binding:"omitempty,gte=0,lte=100"`
	Predicate   string   `json:"predicate" binding:"omitempty,max=20"`
	Description string   `json:"description" binding:"omitempty,max=1000"`
	Order       int      `json:"order" binding:"omitempty,gte=0"`
	IsActive    *bool    `json:"is_active"`
}

// ---------- Administration (checklist & file guru) ----------

type AdministrationResponse struct {
	ID             uuid.UUID  `json:"id"`
	AssignmentID   *uuid.UUID `json:"assignment_id"`
	AcademicYearID uuid.UUID  `json:"academic_year_id"`
	TeacherID      uuid.UUID  `json:"teacher_id"`
	SubjectID      *uuid.UUID `json:"subject_id"`
	ComponentID    uuid.UUID  `json:"component_id"`
	Status         string     `json:"status"`
	FileURL        string     `json:"file_url"`
	FileName       string     `json:"file_name"`
	FileSize       int64      `json:"file_size"`
	Version        int        `json:"version"`
	Note           string     `json:"note"`
	SubmittedAt    *time.Time `json:"submitted_at"`
	ReviewedBy     *uuid.UUID `json:"reviewed_by"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	ReviewNote     string     `json:"review_note"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type SubmitAdministrationRequest struct {
	AssignmentID uuid.UUID `json:"assignment_id" binding:"required"`
	ComponentID  uuid.UUID `json:"component_id" binding:"required"`
	FileURL      string    `json:"file_url" binding:"required,max=500"`
	FileName     string    `json:"file_name" binding:"required,max=255"`
	FileSize     int64     `json:"file_size" binding:"omitempty,gte=0"`
	Note         string    `json:"note" binding:"omitempty,max=1000"`
}

type ReviewAdministrationRequest struct {
	Status     string `json:"status" binding:"required,oneof=approved revision"`
	ReviewNote string `json:"review_note" binding:"omitempty,max=1000"`
}
