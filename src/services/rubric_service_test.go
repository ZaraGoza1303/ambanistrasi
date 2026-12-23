package services

import (
	"context"
	"testing"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fakeRubricRepository struct {
	rubrics []models.Rubric
}

func (f *fakeRubricRepository) FindAll(ctx context.Context) ([]models.Rubric, error) {
	return f.rubrics, nil
}

func (f *fakeRubricRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Rubric, error) {
	for i := range f.rubrics {
		if f.rubrics[i].ID == id {
			return &f.rubrics[i], nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (f *fakeRubricRepository) Create(ctx context.Context, rubric *models.Rubric) error {
	f.rubrics = append(f.rubrics, *rubric)
	return nil
}

func (f *fakeRubricRepository) Update(ctx context.Context, rubric *models.Rubric) error {
	for i := range f.rubrics {
		if f.rubrics[i].ID == rubric.ID {
			f.rubrics[i] = *rubric
			return nil
		}
	}

	return gorm.ErrRecordNotFound
}

func (f *fakeRubricRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func floatPtr(v float64) *float64 {
	return &v
}

func TestRubricCreateValidation(t *testing.T) {
	existing := models.Rubric{
		Base:      models.Base{ID: uuid.New()},
		Name:      "Kurang",
		MinScore:  0,
		MaxScore:  60,
		Predicate: "Kurang",
		IsActive:  true,
	}

	svc := NewRubricService(&fakeRubricRepository{rubrics: []models.Rubric{existing}})
	ctx := context.Background()

	if _, err := svc.Create(ctx, dto.CreateRubricRequest{
		Name:      "Salah",
		MinScore:  floatPtr(70),
		MaxScore:  floatPtr(70),
		Predicate: "Salah",
	}); err == nil {
		t.Fatal("expected error saat skor minimal >= maksimal")
	}

	if _, err := svc.Create(ctx, dto.CreateRubricRequest{
		Name:      "Cukup",
		MinScore:  floatPtr(50),
		MaxScore:  floatPtr(70),
		Predicate: "Cukup",
	}); err == nil {
		t.Fatal("expected error saat rentang tumpang tindih")
	}

	res, err := svc.Create(ctx, dto.CreateRubricRequest{
		Name:      "Cukup",
		MinScore:  floatPtr(61),
		MaxScore:  floatPtr(70),
		Predicate: "Cukup",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Predicate != "Cukup" || res.MinScore != 61 || res.MaxScore != 70 {
		t.Fatalf("unexpected response: %+v", res)
	}
}

func TestRubricUpdateCanSetMinScoreToZero(t *testing.T) {
	rubricID := uuid.New()
	repo := &fakeRubricRepository{rubrics: []models.Rubric{{
		Base:      models.Base{ID: rubricID},
		Name:      "Cukup",
		MinScore:  10,
		MaxScore:  70,
		Predicate: "Cukup",
		IsActive:  true,
	}}}

	svc := NewRubricService(repo)
	res, err := svc.Update(context.Background(), rubricID, dto.UpdateRubricRequest{
		MinScore: floatPtr(0),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.MinScore != 0 {
		t.Fatalf("min_score tidak berubah ke 0: %+v", res)
	}
}
