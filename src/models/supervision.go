package models

import (
	"time"

	"github.com/google/uuid"
)

type SupervisionStatus string

const (
	SupervisionDraft      SupervisionStatus = "draft"
	SupervisionInProgress SupervisionStatus = "in_progress"
	SupervisionFinalized  SupervisionStatus = "finalized"
)

type Supervision struct {
	Base
	TeacherID      uuid.UUID         `gorm:"type:uuid;not null;index" json:"teacher_id"`
	SupervisorID   uuid.UUID         `gorm:"type:uuid;not null;index" json:"supervisor_id"`
	AcademicYearID uuid.UUID         `gorm:"type:uuid;not null;index" json:"academic_year_id"`
	Date           time.Time         `gorm:"not null" json:"date"`
	Status         SupervisionStatus `gorm:"type:varchar(20);not null;default:'draft';index" json:"status"`
	FinalScore     *float64          `gorm:"type:numeric(5,2)" json:"final_score"`
	Predicate      string            `gorm:"size:20" json:"predicate"`
	Notes          string            `gorm:"type:text" json:"notes"`
	// Snapshot hasil finalisasi (JSON).
	Snapshot string             `gorm:"type:jsonb" json:"snapshot"`
	Scores   []SupervisionScore `gorm:"foreignKey:SupervisionID" json:"scores,omitempty"`
}

func (Supervision) TableName() string {
	return "supervisions"
}

type SupervisionScore struct {
	Base
	SupervisionID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_supervision_component" json:"supervision_id"`
	ComponentID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_supervision_component" json:"component_id"`
	Score         float64   `gorm:"type:numeric(5,2);not null" json:"score"`
	Note          string    `gorm:"type:text" json:"note"`
}

func (SupervisionScore) TableName() string {
	return "supervision_scores"
}
