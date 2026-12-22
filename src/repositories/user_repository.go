package repositories

import (
	"context"
	"fmt"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.User, dto.PaginationMeta, error)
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

func (r *userRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.User, dto.PaginationMeta, error) {
	base := r.db.WithContext(ctx).Model(&models.User{})

	if search := strings.TrimSpace(query.Search); search != "" {
		like := "%" + search + "%"
		base = base.Where("name ILIKE ? OR email ILIKE ? OR nip ILIKE ? OR phone ILIKE ?", like, like, like, like)
	}

	page := query.Page
	if page < 1 {
		page = 1
	}

	limit := query.Limit
	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	var order string
	if strings.EqualFold(query.Order, "asc") {
		order = "ASC"
	} else {
		order = "DESC"
	}

	sortBy := "created_at"
	switch query.SortBy {
	case "name", "email", "role", "nip", "phone", "last_login_at", "created_at", "updated_at":
		sortBy = query.SortBy
	}

	var users []models.User
	err := base.
		Order(fmt.Sprintf("%s %s, id %s", sortBy, order, order)).
		Limit(limit).
		Offset(offset).
		Find(&users).Error

	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	paginationMetaRes := dto.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return users, paginationMetaRes, nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return err
	}

	return nil
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		return err
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.User{}, "id = ?", id).Error; err != nil {
		return err
	}

	return nil
}
