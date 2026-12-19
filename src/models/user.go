package models

import "time"

type UserRole string

const (
	RoleAdmin         UserRole = "admin"
	RoleKepalaSekolah UserRole = "kepala_sekolah"
	RoleGuru          UserRole = "guru"
	RoleSupervisor    UserRole = "supervisor"
)

type User struct {
	Base
	Name         string     `gorm:"size:150;not null" json:"name"`
	Email        string     `gorm:"size:150;not null;uniqueIndex" json:"email"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Role         UserRole   `gorm:"type:varchar(30);not null;default:'guru';index" json:"role"`
	NIP          string     `gorm:"size:50;index" json:"nip"`
	Phone        string     `gorm:"size:30" json:"phone"`
	AvatarURL    string     `gorm:"size:255" json:"avatar_url"`
	IsActive     bool       `gorm:"not null;default:true" json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at"`
}

func (User) TableName() string {
	return "users"
}
