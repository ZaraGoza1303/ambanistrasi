package models

import (
	"time"

	"github.com/google/uuid"
)

type AdministrationStatus string

const (
	AdministrationDraft     AdministrationStatus = "draft"
	AdministrationSubmitted AdministrationStatus = "submitted"
	AdministrationRevision  AdministrationStatus = "revision"
	AdministrationApproved  AdministrationStatus = "approved"
)

type Administration struct {
	Base
	AssignmentID   *uuid.UUID           `gorm:"type:uuid;index" json:"assignment_id"`
	AcademicYearID uuid.UUID            `gorm:"type:uuid;not null;index" json:"academic_year_id"`
	TeacherID      uuid.UUID            `gorm:"type:uuid;not null;index" json:"teacher_id"`
	SubjectID      *uuid.UUID           `gorm:"type:uuid;index" json:"subject_id"`
	ComponentID    uuid.UUID            `gorm:"type:uuid;not null;index" json:"component_id"`
	Status         AdministrationStatus `gorm:"type:varchar(20);not null;default:'draft';index" json:"status"`
	FileURL        string               `gorm:"size:500" json:"file_url"`
	FileName       string               `gorm:"size:255" json:"file_name"`
	FileSize       int64                `json:"file_size"`
	Version        int                  `gorm:"not null;default:1" json:"version"`
	Note           string               `gorm:"type:text" json:"note"`
	SubmittedAt    *time.Time           `json:"submitted_at"`
	ReviewedBy     *uuid.UUID           `gorm:"type:uuid" json:"reviewed_by"`
	ReviewedAt     *time.Time           `json:"reviewed_at"`
	ReviewNote     string               `gorm:"type:text" json:"review_note"`
}

func (Administration) TableName() string {
	return "administrations"
}
