package database

import (
	"log"

	"ambanistrasi/src/models"

	"gorm.io/gorm"
)

// administrationScopeIndexes menjaga satu slot per kombinasi sesuai scope komponen.
// Index parsial dipakai karena tiap scope punya bentuk kunci yang berbeda.
var administrationScopeIndexes = []string{
	`DROP INDEX IF EXISTS idx_administration_assignment_component`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_administrations_per_guru
		ON administrations (academic_year_id, teacher_id, component_id)
		WHERE assignment_id IS NULL AND subject_id IS NULL AND deleted_at IS NULL`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_administrations_per_mapel
		ON administrations (academic_year_id, teacher_id, subject_id, component_id)
		WHERE assignment_id IS NULL AND subject_id IS NOT NULL AND deleted_at IS NULL`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_administrations_per_kelas
		ON administrations (assignment_id, component_id)
		WHERE assignment_id IS NOT NULL AND deleted_at IS NULL`,
}

// prepareAdministrationsTable mengisi kolom scope baru dari teaching_assignments
// agar AutoMigrate bisa menambahkan kolom NOT NULL tanpa gagal pada data lama.
func prepareAdministrationsTable(db *gorm.DB) error {
	if !db.Migrator().HasTable(&models.Administration{}) {
		return nil
	}

	statements := []string{
		`ALTER TABLE administrations ADD COLUMN IF NOT EXISTS academic_year_id uuid`,
		`ALTER TABLE administrations ADD COLUMN IF NOT EXISTS teacher_id uuid`,
		`ALTER TABLE administrations ADD COLUMN IF NOT EXISTS subject_id uuid`,
		`ALTER TABLE administrations ALTER COLUMN assignment_id DROP NOT NULL`,
		`UPDATE administrations a
			SET academic_year_id = ta.academic_year_id,
				teacher_id = ta.teacher_id,
				subject_id = ta.subject_id
			FROM teaching_assignments ta
			WHERE a.assignment_id = ta.id
			  AND (a.academic_year_id IS NULL OR a.teacher_id IS NULL)`,
	}

	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}

	// Baris lama tanpa assignment yang valid tidak punya pemilik; buang agar kolom bisa NOT NULL.
	result := db.Exec(`DELETE FROM administrations WHERE academic_year_id IS NULL OR teacher_id IS NULL`)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		log.Printf("[WARN] %d baris administrations tanpa assignment valid dihapus saat migrasi", result.RowsAffected)
	}

	for _, statement := range []string{
		`ALTER TABLE administrations ALTER COLUMN academic_year_id SET NOT NULL`,
		`ALTER TABLE administrations ALTER COLUMN teacher_id SET NOT NULL`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}

	return nil
}

func migrateAdministrationScopeIndexes(db *gorm.DB) error {
	for _, statement := range administrationScopeIndexes {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}

	return nil
}
