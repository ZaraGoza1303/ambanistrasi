package models

import "time"

type Semester string

const (
	SemesterGanjil Semester = "ganjil"
	SemesterGenap  Semester = "genap"
)

type AcademicYear struct {
	Base
	Name      string    `gorm:"size:20;not null;uniqueIndex:idx_academic_year_semester" json:"name"`
	Semester  Semester  `gorm:"type:varchar(20);not null;uniqueIndex:idx_academic_year_semester" json:"semester"`
	StartDate time.Time `gorm:"not null" json:"start_date"`
	EndDate   time.Time `gorm:"not null" json:"end_date"`
	IsActive  bool      `gorm:"not null;default:false;index" json:"is_active"`
}

func (AcademicYear) TableName() string {
	return "academic_years"
}
