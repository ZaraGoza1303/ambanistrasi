package models

type Rubric struct {
	Base
	Name        string  `gorm:"size:100;not null" json:"name"`
	MinScore    float64 `gorm:"type:numeric(5,2);not null" json:"min_score"`
	MaxScore    float64 `gorm:"type:numeric(5,2);not null" json:"max_score"`
	Predicate   string  `gorm:"size:20;not null" json:"predicate"`
	Description string  `gorm:"type:text" json:"description"`
	Order       int     `gorm:"not null;default:0" json:"order"`
	IsActive    bool    `gorm:"not null;default:true" json:"is_active"`
}

func (Rubric) TableName() string {
	return "rubrics"
}
