package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.User, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.User, int64, error) {
	// TODO: filter, count, pagination, sorting.
	return nil, 0, helper.NotImplemented("user.FindAll")
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, helper.NotImplemented("user.FindByID")
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return nil, helper.NotImplemented("user.FindByEmail")
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return helper.NotImplemented("user.Create")
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	return helper.NotImplemented("user.Update")
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("user.Delete")
}
