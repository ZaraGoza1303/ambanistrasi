package database

import (
	"ambanistrasi/src/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type componentSeed struct {
	Code  string
	Name  string
	Scope models.ComponentScope
}

// componentSeeds adalah komponen administrasi awal.
// Jumlahnya tidak dipakai di rumus apa pun; scope dibaca per komponen.
var componentSeeds = []componentSeed{
	{Code: "KALDIK", Name: "Kalender Pendidikan", Scope: models.ComponentScopePerGuru},
	{Code: "JADWAL_TM", Name: "Jadwal Tatap Muka", Scope: models.ComponentScopePerGuru},
	{Code: "BUKU_GURU", Name: "Buku Guru", Scope: models.ComponentScopePerGuru},
	{Code: "PROTA", Name: "Program Tahunan", Scope: models.ComponentScopePerMapel},
	{Code: "PROMES", Name: "Program Semester", Scope: models.ComponentScopePerMapel},
	{Code: "ATP", Name: "Alur Tujuan Pembelajaran", Scope: models.ComponentScopePerMapel},
	{Code: "MODUL_AJAR", Name: "Modul Ajar", Scope: models.ComponentScopePerMapel},
	{Code: "KKTP", Name: "Kriteria Ketercapaian Tujuan Pembelajaran", Scope: models.ComponentScopePerMapel},
	{Code: "BUKU_SISWA", Name: "Buku Siswa", Scope: models.ComponentScopePerMapel},
	{Code: "AGENDA", Name: "Agenda Kelas", Scope: models.ComponentScopePerKelas},
	{Code: "DAFTAR_NIL", Name: "Daftar Nilai", Scope: models.ComponentScopePerKelas},
	{Code: "ABSENSI", Name: "Absensi", Scope: models.ComponentScopePerKelas},
}

// SeedComponents mengisi komponen awal tanpa menimpa data yang sudah ada.
func SeedComponents(db *gorm.DB) error {
	components := make([]models.Component, 0, len(componentSeeds))
	for i, seed := range componentSeeds {
		components = append(components, models.Component{
			Code:       seed.Code,
			Name:       seed.Name,
			Category:   models.ComponentCategoryAdministration,
			Scope:      seed.Scope,
			Order:      i,
			IsRequired: true,
			IsActive:   true,
		})
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"scope"}),
	}).Create(&components).Error
}
