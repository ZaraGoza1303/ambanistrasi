package services

import (
	"context"
	"testing"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type fakeComponentRepository struct {
	components []models.Component
}

func (f *fakeComponentRepository) FindAll(ctx context.Context, query dto.PaginationQuery) ([]models.Component, int64, error) {
	return f.components, int64(len(f.components)), nil
}

func (f *fakeComponentRepository) FindActive(ctx context.Context) ([]models.Component, error) {
	active := make([]models.Component, 0, len(f.components))
	for _, component := range f.components {
		if component.IsActive {
			active = append(active, component)
		}
	}

	return active, nil
}

func (f *fakeComponentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Component, error) {
	for i := range f.components {
		if f.components[i].ID == id {
			return &f.components[i], nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (f *fakeComponentRepository) Create(ctx context.Context, component *models.Component) error {
	f.components = append(f.components, *component)
	return nil
}

func (f *fakeComponentRepository) Update(ctx context.Context, component *models.Component) error {
	for i := range f.components {
		if f.components[i].ID == component.ID {
			f.components[i] = *component
			return nil
		}
	}

	return gorm.ErrRecordNotFound
}

func (f *fakeComponentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (f *fakeComponentRepository) Reorder(ctx context.Context, ids []uuid.UUID) error {
	for i, id := range ids {
		for j := range f.components {
			if f.components[j].ID == id {
				f.components[j].Order = i
			}
		}
	}

	return nil
}

func TestComponentCreateValidation(t *testing.T) {
	svc := NewComponentService(&fakeComponentRepository{})
	ctx := context.Background()

	if _, err := svc.Create(ctx, dto.CreateComponentRequest{
		Code:     "ADM-01",
		Name:     " ",
		Category: "administration",
	}); err == nil {
		t.Fatal("expected error saat nama kosong")
	}

	if _, err := svc.Create(ctx, dto.CreateComponentRequest{
		Code:     "ADM-01",
		Name:     "Silabus",
		Category: "administration",
		Weight:   101,
	}); err == nil {
		t.Fatal("expected error saat bobot lebih dari 100")
	}

	res, err := svc.Create(ctx, dto.CreateComponentRequest{
		Code:     "ADM-01",
		Name:     "Silabus",
		Category: "administration",
		Weight:   20,
		Order:    1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsActive || res.Weight != 20 || res.Order != 1 {
		t.Fatalf("unexpected response: %+v", res)
	}
}

func TestComponentUpdateCanResetWeightAndOrder(t *testing.T) {
	componentID := uuid.New()
	repo := &fakeComponentRepository{components: []models.Component{{
		Base:     models.Base{ID: componentID},
		Code:     "ADM-01",
		Name:     "Silabus",
		Category: models.ComponentCategoryAdministration,
		Weight:   25,
		Order:    3,
		IsActive: true,
	}}}

	svc := NewComponentService(repo)
	weight := 0.0
	order := 0
	active := false

	res, err := svc.Update(context.Background(), componentID, dto.UpdateComponentRequest{
		Weight:   &weight,
		Order:    &order,
		IsActive: &active,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Weight != 0 || res.Order != 0 || res.IsActive {
		t.Fatalf("weight/order/is_active tidak ter-update: %+v", res)
	}
}

func TestComponentReorder(t *testing.T) {
	first := uuid.New()
	second := uuid.New()
	repo := &fakeComponentRepository{components: []models.Component{
		{Base: models.Base{ID: first}, Name: "Pertama", Order: 0},
		{Base: models.Base{ID: second}, Name: "Kedua", Order: 1},
	}}

	svc := NewComponentService(repo)

	if err := svc.Reorder(context.Background(), []uuid.UUID{second, first}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.components[0].Order != 1 || repo.components[1].Order != 0 {
		t.Fatalf("urutan tidak berubah: %+v", repo.components)
	}

	if err := svc.Reorder(context.Background(), []uuid.UUID{first, first}); err == nil {
		t.Fatal("expected error saat ID duplikat")
	}
}
