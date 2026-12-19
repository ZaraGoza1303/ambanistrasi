package models

type ComponentCategory string

const (
	ComponentCategoryAdministration ComponentCategory = "administration"
	ComponentCategorySupervision    ComponentCategory = "supervision"
)

type Component struct {
	Base
	Code        string            `gorm:"size:50;not null;uniqueIndex" json:"code"`
	Name        string            `gorm:"size:150;not null" json:"name"`
	Description string            `gorm:"type:text" json:"description"`
	Category    ComponentCategory `gorm:"type:varchar(30);not null;default:'administration';index" json:"category"`
	Weight      float64           `gorm:"type:numeric(5,2);not null;default:0" json:"weight"`
	Order       int               `gorm:"not null;default:0" json:"order"`
	IsRequired  bool              `gorm:"not null;default:true" json:"is_required"`
	IsActive    bool              `gorm:"not null;default:true" json:"is_active"`
}

func (Component) TableName() string {
	return "components"
}
