package models

// ClassLevel adalah pilihan tingkatan kelas.
type ClassLevel struct {
	Base
	Name     string `gorm:"size:20;not null;uniqueIndex" json:"name"`
	Order    int    `gorm:"not null;default:0" json:"order"`
	IsActive bool   `gorm:"not null;default:true" json:"is_active"`
}

func (ClassLevel) TableName() string {
	return "class_levels"
}
