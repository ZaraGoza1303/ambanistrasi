package services

import (
	"testing"

	"ambanistrasi/src/models"

	"github.com/google/uuid"
)

func TestCalculateFinalScore(t *testing.T) {
	componentA := models.Component{Base: models.Base{ID: uuid.New()}, Weight: 20}
	componentB := models.Component{Base: models.Base{ID: uuid.New()}, Weight: 30}

	scores := []models.SupervisionScore{
		{ComponentID: componentA.ID, Score: 80},
		{ComponentID: componentB.ID, Score: 90},
	}

	got, err := calculateFinalScore(scores, []models.Component{componentA, componentB})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// (80 + 90) / (20 + 30) * 100
	want := 340.0
	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}

	if _, err := calculateFinalScore(scores, []models.Component{
		{Base: models.Base{ID: componentA.ID}, Weight: 0},
		{Base: models.Base{ID: componentB.ID}, Weight: 0},
	}); err == nil {
		t.Fatal("expected error saat total bobot 0")
	}
}

func TestMatchRubricIsContinuous(t *testing.T) {
	rubrics := []models.Rubric{
		{MinScore: 0, MaxScore: 60, Predicate: "Kurang", IsActive: true},
		{MinScore: 61, MaxScore: 70, Predicate: "Cukup", IsActive: true},
		{MinScore: 71, MaxScore: 80, Predicate: "Baik", IsActive: true},
		{MinScore: 81, MaxScore: 100, Predicate: "Sangat Baik", IsActive: true},
	}

	tests := []struct {
		score float64
		want  string
	}{
		{score: 90.50, want: "Sangat Baik"},
		{score: 70.50, want: "Cukup"}, // celah 70-71, jarak sama -> rubrik bawah
		{score: -5, want: "Kurang"},
	}

	for _, tt := range tests {
		got, err := matchRubric(tt.score, rubrics)
		if err != nil {
			t.Fatalf("matchRubric(%v) error: %v", tt.score, err)
		}
		if got.Predicate != tt.want {
			t.Fatalf("matchRubric(%v) = %q, want %q", tt.score, got.Predicate, tt.want)
		}
	}

	if _, err := matchRubric(80, nil); err == nil {
		t.Fatal("expected error saat tidak ada rubrik aktif")
	}
}
