package models

type Subject struct {
	Base
	Code        string `gorm:"size:30;not null;uniqueIndex" json:"code"`
	Name        string `gorm:"size:150;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	IsActive    bool   `gorm:"not null;default:true" json:"is_active"`
}

func (Subject) TableName() string {
	return "subjects"
}
