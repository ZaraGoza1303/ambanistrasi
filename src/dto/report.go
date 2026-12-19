package dto

import (
	"time"

	"github.com/google/uuid"
)

type ReportFilter struct {
	AcademicYearID *uuid.UUID `form:"academic_year_id" binding:"omitempty"`
	ClassroomID    *uuid.UUID `form:"classroom_id" binding:"omitempty"`
	TeacherID      *uuid.UUID `form:"teacher_id" binding:"omitempty"`
}

type AdministrationRecapItem struct {
	TeacherID        uuid.UUID `json:"teacher_id"`
	TeacherName      string    `json:"teacher_name"`
	SubjectName      string    `json:"subject_name"`
	ClassroomName    string    `json:"classroom_name"`
	AcademicYearName string    `json:"academic_year_name"`
	TotalComponents  int       `json:"total_components"`
	Approved         int       `json:"approved"`
	Revision         int       `json:"revision"`
	Pending          int       `json:"pending"`
	Percentage       float64   `json:"percentage"`
}

type SupervisionRecapItem struct {
	SupervisionID  uuid.UUID `json:"supervision_id"`
	TeacherID      uuid.UUID `json:"teacher_id"`
	TeacherName    string    `json:"teacher_name"`
	SupervisorName string    `json:"supervisor_name"`
	Date           time.Time `json:"date"`
	Status         string    `json:"status"`
	FinalScore     *float64  `json:"final_score"`
	Predicate      string    `json:"predicate"`
}
