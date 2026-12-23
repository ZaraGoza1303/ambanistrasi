package services

import (
	"testing"

	"ambanistrasi/src/models"
)

func TestParseSemester(t *testing.T) {
	tests := []struct {
		input string
		want  models.Semester
	}{
		{"ganjil", models.SemesterGanjil},
		{"GANJIL", models.SemesterGanjil},
		{" genap ", models.SemesterGenap},
	}

	for _, tt := range tests {
		got, err := parseSemester(tt.input)
		if err != nil {
			t.Fatalf("parseSemester(%q) error: %v", tt.input, err)
		}
		if got != tt.want {
			t.Fatalf("parseSemester(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}

	if _, err := parseSemester("tengah"); err == nil {
		t.Fatal("expected error untuk semester tidak valid")
	}
}

func TestParseAcademicDate(t *testing.T) {
	got, err := parseAcademicDate("2026-07-01", "Tanggal mulai")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Format(academicYearDateLayout) != "2026-07-01" {
		t.Fatalf("unexpected date: %v", got)
	}

	if _, err := parseAcademicDate("01-07-2026", "Tanggal mulai"); err == nil {
		t.Fatal("expected error untuk format tanggal salah")
	}
}
