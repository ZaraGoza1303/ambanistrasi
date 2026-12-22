package dto

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
)

type UserResponse struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	NIP         string     `json:"nip"`
	Phone       string     `json:"phone"`
	AvatarURL   string     `json:"avatar_url"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=150"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required,oneof=admin kepala_sekolah guru supervisor"`
	NIP      string `json:"nip" binding:"omitempty,max=50"`
	Phone    string `json:"phone" binding:"omitempty,max=30"`
}

type UpdateUserRequest struct {
	Name     string `json:"name" binding:"omitempty,min=2,max=150"`
	Email    string `json:"email" binding:"omitempty,email"`
	Role     string `json:"role" binding:"omitempty,oneof=admin kepala_sekolah guru supervisor"`
	NIP      string `json:"nip" binding:"omitempty,max=50"`
	Phone    string `json:"phone" binding:"omitempty,max=30"`
	IsActive *bool  `json:"is_active"`
}

type UpdateProfileRequest struct {
	Name   *string               `form:"name" binding:"omitempty,min=2,max=150"`
	Email  *string               `form:"email" binding:"omitempty,email"`
	Phone  *string               `form:"phone" binding:"omitempty,max=30"`
	Avatar *multipart.FileHeader `form:"avatar"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=72"`
}
