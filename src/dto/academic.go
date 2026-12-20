package dto

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Academic Year ----------

type AcademicYearResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Semester  string    `json:"semester"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateAcademicYearRequest struct {
	Name      string `json:"name" binding:"required,max=20"`
	Semester  string `json:"semester" binding:"required,max=20"`
	StartDate string `json:"start_date" binding:"required,datetime=2006-01-02"`
	EndDate   string `json:"end_date" binding:"required,datetime=2006-01-02"`
}

type UpdateAcademicYearRequest struct {
	Name      string `json:"name" binding:"omitempty,max=20"`
	Semester  string `json:"semester" binding:"omitempty,max=20"`
	StartDate string `json:"start_date" binding:"omitempty,datetime=2006-01-02"`
	EndDate   string `json:"end_date" binding:"omitempty,datetime=2006-01-02"`
}

// ---------- Subject ----------

type SubjectResponse struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSubjectRequest struct {
	Code        string `json:"code" binding:"required,max=30"`
	Name        string `json:"name" binding:"required,max=150"`
	Description string `json:"description" binding:"omitempty,max=1000"`
}

type UpdateSubjectRequest struct {
	Code        string `json:"code" binding:"omitempty,max=30"`
	Name        string `json:"name" binding:"omitempty,max=150"`
	Description string `json:"description" binding:"omitempty,max=1000"`
	IsActive    *bool  `json:"is_active"`
}

// ---------- Classroom ----------

type ClassroomResponse struct {
	ID                uuid.UUID  `json:"id"`
	Name              string     `json:"name"`
	ClassLevelID      uuid.UUID  `json:"class_level_id"`
	Level             string     `json:"level"`
	Major             string     `json:"major"`
	HomeroomTeacherID *uuid.UUID `json:"homeroom_teacher_id"`
	IsActive          bool       `json:"is_active"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type CreateClassroomRequest struct {
	Name              string     `json:"name" binding:"required,max=50"`
	ClassLevelID      uuid.UUID  `json:"class_level_id" binding:"required"`
	Major             string     `json:"major" binding:"omitempty,max=50"`
	HomeroomTeacherID *uuid.UUID `json:"homeroom_teacher_id"`
}

type UpdateClassroomRequest struct {
	Name              string     `json:"name" binding:"omitempty,max=50"`
	ClassLevelID      *uuid.UUID `json:"class_level_id" binding:"omitempty"`
	Major             string     `json:"major" binding:"omitempty,max=50"`
	HomeroomTeacherID *uuid.UUID `json:"homeroom_teacher_id"`
	IsActive          *bool      `json:"is_active"`
}
