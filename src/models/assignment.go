package models

import "github.com/google/uuid"

type AssignmentStatus string

const (
	AssignmentActive   AssignmentStatus = "active"
	AssignmentInactive AssignmentStatus = "inactive"
)

type TeachingAssignment struct {
	Base
	AcademicYearID uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assignment_unique" json:"academic_year_id"`
	TeacherID      uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assignment_unique;index" json:"teacher_id"`
	SubjectID      uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assignment_unique" json:"subject_id"`
	ClassroomID    uuid.UUID        `gorm:"type:uuid;not null;uniqueIndex:idx_assignment_unique" json:"classroom_id"`
	Status         AssignmentStatus `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
}

func (TeachingAssignment) TableName() string {
	return "teaching_assignments"
}
