package dto

import (
	"time"

	"github.com/google/uuid"
)

type SupervisionScoreResponse struct {
	ID          uuid.UUID `json:"id"`
	ComponentID uuid.UUID `json:"component_id"`
	Score       float64   `json:"score"`
	Note        string    `json:"note"`
}

type SupervisionResponse struct {
	ID             uuid.UUID                  `json:"id"`
	TeacherID      uuid.UUID                  `json:"teacher_id"`
	SupervisorID   uuid.UUID                  `json:"supervisor_id"`
	AcademicYearID uuid.UUID                  `json:"academic_year_id"`
	Date           time.Time                  `json:"date"`
	Status         string                     `json:"status"`
	FinalScore     *float64                   `json:"final_score"`
	Predicate      string                     `json:"predicate"`
	Notes          string                     `json:"notes"`
	Snapshot       any                        `json:"snapshot"`
	Scores         []SupervisionScoreResponse `json:"scores,omitempty"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
}

type CreateSupervisionRequest struct {
	TeacherID      uuid.UUID `json:"teacher_id" binding:"required"`
	AcademicYearID uuid.UUID `json:"academic_year_id" binding:"required"`
	Date           string    `json:"date" binding:"required,datetime=2006-01-02"`
	Notes          string    `json:"notes" binding:"omitempty,max=2000"`
}

type UpdateSupervisionRequest struct {
	Date  string `json:"date" binding:"omitempty,datetime=2006-01-02"`
	Notes string `json:"notes" binding:"omitempty,max=2000"`
}

type SupervisionScoreRequest struct {
	ComponentID uuid.UUID `json:"component_id" binding:"required"`
	Score       float64   `json:"score" binding:"required,gte=0,lte=100"`
	Note        string    `json:"note" binding:"omitempty,max=1000"`
}

type FinalizeSupervisionRequest struct {
	Notes string `json:"notes" binding:"omitempty,max=2000"`
}
