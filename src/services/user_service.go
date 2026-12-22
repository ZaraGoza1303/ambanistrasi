package services

import (
	"context"
	"errors"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	avatarDir       = "uploads/avatars"
	avatarURLPrefix = "/uploads/avatars"
)

type UserService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.UserResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	Create(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteAvatar(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.UserResponse, dto.PaginationMeta, error) {
	users, meta, err := s.userRepo.FindAll(ctx, query)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	result := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		result = append(result, *helper.ToUserResponse(&user))
	}

	return result, meta, nil
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToUserResponse(user), nil
}

func (s *userService) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	return helper.ToUserResponse(user), nil
}

func (s *userService) Create(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama user wajib diisi")
	}

	email := strings.TrimSpace(req.Email)
	if _, err := s.userRepo.FindByEmail(ctx, email); err == nil {
		return nil, helper.Conflict("Email sudah digunakan")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := helper.GenerateHashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := models.User{
		Name:         name,
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         models.UserRole(req.Role),
		NIP:          strings.TrimSpace(req.NIP),
		Phone:        strings.TrimSpace(req.Phone),
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, &user); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Email sudah digunakan")
		}
		return nil, err
	}

	return helper.ToUserResponse(&user), nil
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	existsUser, err := s.userRepo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		existsUser.Name = strings.TrimSpace(req.Name)
	}
	if req.Email != "" {
		email := strings.TrimSpace(req.Email)
		existing, err := s.userRepo.FindByEmail(ctx, email)
		if err == nil && existing.ID != id {
			return nil, helper.Conflict("Email sudah digunakan")
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		existsUser.Email = email
	}
	if req.Role != "" {
		existsUser.Role = models.UserRole(req.Role)
	}
	if req.NIP != "" {
		existsUser.NIP = strings.TrimSpace(req.NIP)
	}
	if req.Phone != "" {
		existsUser.Phone = strings.TrimSpace(req.Phone)
	}
	if req.IsActive != nil {
		existsUser.IsActive = *req.IsActive
	}

	if err := s.userRepo.Update(ctx, existsUser); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Email sudah digunakan")
		}
		return nil, err
	}

	return helper.ToUserResponse(existsUser), nil
}

func (s *userService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	existsUser, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	if req.Name == nil && req.Email == nil && req.Phone == nil && req.Avatar == nil {
		return helper.ToUserResponse(existsUser), nil
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, helper.BadRequest("Nama user wajib diisi")
		}
		existsUser.Name = name
	}
	if req.Email != nil {
		email := strings.TrimSpace(*req.Email)
		if email == "" {
			return nil, helper.BadRequest("Email user wajib diisi")
		}
		if email != existsUser.Email {
			existing, err := s.userRepo.FindByEmail(ctx, email)
			if err == nil && existing.ID != userID {
				return nil, helper.Conflict("Email sudah digunakan")
			}
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, err
			}
			existsUser.Email = email
		}
	}
	if req.Phone != nil {
		existsUser.Phone = strings.TrimSpace(*req.Phone)
	}

	var oldAvatarURL, newAvatarURL string
	if req.Avatar != nil {
		newAvatarURL, err = saveImageUpload(req.Avatar, avatarDir, avatarURLPrefix, "avatar", "avatar")
		if err != nil {
			return nil, err
		}
		oldAvatarURL = existsUser.AvatarURL
		existsUser.AvatarURL = newAvatarURL
	}

	if err := s.userRepo.Update(ctx, existsUser); err != nil {
		if newAvatarURL != "" {
			deleteImageUpload(newAvatarURL, avatarDir, avatarURLPrefix, "avatar")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, helper.Conflict("Email sudah digunakan")
		}
		return nil, err
	}

	if newAvatarURL != "" {
		deleteImageUpload(oldAvatarURL, avatarDir, avatarURLPrefix, "avatar")
	}

	return helper.ToUserResponse(existsUser), nil
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.userRepo.FindByID(ctx, id); errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("User tidak ditemukan")
	} else if err != nil {
		return err
	}

	if err := s.userRepo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *userService) DeleteAvatar(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	existsUser, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}

	oldAvatarURL := existsUser.AvatarURL
	if oldAvatarURL == "" {
		return helper.ToUserResponse(existsUser), nil
	}

	existsUser.AvatarURL = ""
	if err := s.userRepo.Update(ctx, existsUser); err != nil {
		return nil, err
	}

	deleteImageUpload(oldAvatarURL, avatarDir, avatarURLPrefix, "avatar")

	return helper.ToUserResponse(existsUser), nil
}

func (s *userService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	existsUser, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return helper.NotFound("User tidak ditemukan")
	}
	if err != nil {
		return err
	}

	if _, err := helper.ComparePassword(existsUser.PasswordHash, req.OldPassword); err != nil {
		return helper.BadRequest("Password lama tidak sesuai")
	}

	hashedPassword, err := helper.GenerateHashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	existsUser.PasswordHash = hashedPassword
	if err := s.userRepo.Update(ctx, existsUser); err != nil {
		return err
	}

	return nil
}
