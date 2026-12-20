package dto

import (
	"time"

	"github.com/google/uuid"
)

type SchoolProfileResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	NPSN           string    `json:"npsn"`
	Address        string    `json:"address"`
	Phone          string    `json:"phone"`
	Email          string    `json:"email"`
	Website        string    `json:"website"`
	HeadmasterName string    `json:"headmaster_name"`
	HeadmasterNIP  string    `json:"headmaster_nip"`
	Accreditation  string    `json:"accreditation"`
	LogoURL        string    `json:"logo_url"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UpdateSchoolProfileRequest struct {
	Name           string `json:"name" binding:"required,max=150"`
	NPSN           string `json:"npsn" binding:"omitempty,max=20"`
	Address        string `json:"address" binding:"omitempty,max=2000"`
	Phone          string `json:"phone" binding:"omitempty,max=30"`
	Email          string `json:"email" binding:"omitempty,email,max=150"`
	Website        string `json:"website" binding:"omitempty,max=255"`
	HeadmasterName string `json:"headmaster_name" binding:"omitempty,max=150"`
	HeadmasterNIP  string `json:"headmaster_nip" binding:"omitempty,max=50"`
	Accreditation  string `json:"accreditation" binding:"omitempty,max=50"`
}
