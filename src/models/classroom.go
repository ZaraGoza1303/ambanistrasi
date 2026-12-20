package models

import "github.com/google/uuid"

type Classroom struct {
	Base
	Name              string     `gorm:"size:50;not null" json:"name"`
	ClassLevelID      uuid.UUID  `gorm:"type:uuid;not null;index" json:"class_level_id"`
	ClassLevel        ClassLevel `gorm:"foreignKey:ClassLevelID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"class_level,omitempty"`
	Major             string     `gorm:"size:50" json:"major"`
	HomeroomTeacherID *uuid.UUID `gorm:"type:uuid;index" json:"homeroom_teacher_id"`
	IsActive          bool       `gorm:"not null;default:true" json:"is_active"`
}

func (Classroom) TableName() string {
	return "classrooms"
}
