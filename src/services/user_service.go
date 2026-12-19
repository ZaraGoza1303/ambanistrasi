package services

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

type UserService interface {
	GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.UserResponse, dto.PaginationMeta, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	Create(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetAll(ctx context.Context, query dto.PaginationQuery) ([]dto.UserResponse, dto.PaginationMeta, error) {
	return nil, dto.PaginationMeta{}, helper.NotImplemented("user.GetAll")
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	return nil, helper.NotImplemented("user.GetByID")
}

func (s *userService) Create(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// TODO: hash password, cek email unik, simpan user.
	return nil, helper.NotImplemented("user.Create")
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	return nil, helper.NotImplemented("user.Update")
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("user.Delete")
}

func (s *userService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	return helper.NotImplemented("user.ChangePassword")
}
