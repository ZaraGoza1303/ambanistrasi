package repositories

import (
	"context"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SubjectRepository interface {
	FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Subject, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Subject, error)
	Create(ctx context.Context, subject *models.Subject) error
	Update(ctx context.Context, subject *models.Subject) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type subjectRepository struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) SubjectRepository {
	return &subjectRepository{db: db}
}

func (r *subjectRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Subject, int64, error) {
	return nil, 0, helper.NotImplemented("subject.FindAll")
}

func (r *subjectRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Subject, error) {
	return nil, helper.NotImplemented("subject.FindByID")
}

func (r *subjectRepository) Create(ctx context.Context, subject *models.Subject) error {
	return helper.NotImplemented("subject.Create")
}

func (r *subjectRepository) Update(ctx context.Context, subject *models.Subject) error {
	return helper.NotImplemented("subject.Update")
}

func (r *subjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.NotImplemented("subject.Delete")
}
