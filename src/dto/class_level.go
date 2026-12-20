package dto

import (
	"time"

	"github.com/google/uuid"
)

type ClassLevelResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Order     int       `json:"order"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateClassLevelRequest struct {
	Name     string `json:"name" binding:"required,max=20"`
	Order    int    `json:"order" binding:"omitempty,gte=0"`
	IsActive *bool  `json:"is_active"`
}

type UpdateClassLevelRequest struct {
	Name     string `json:"name" binding:"omitempty,max=20"`
	Order    *int   `json:"order" binding:"omitempty,gte=0"`
	IsActive *bool  `json:"is_active"`
}
