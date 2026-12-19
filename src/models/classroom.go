package models

import "github.com/google/uuid"

type Classroom struct {
	Base
	Name              string     `gorm:"size:50;not null" json:"name"`
	Level             string     `gorm:"size:10;not null" json:"level"` // X, XI, XII
	Major             string     `gorm:"size:50" json:"major"`
	HomeroomTeacherID *uuid.UUID `gorm:"type:uuid;index" json:"homeroom_teacher_id"`
	IsActive          bool       `gorm:"not null;default:true" json:"is_active"`
}

func (Classroom) TableName() string {
	return "classrooms"
}
