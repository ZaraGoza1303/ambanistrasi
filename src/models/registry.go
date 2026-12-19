package models

// All mengembalikan daftar model untuk AutoMigrate.
func All() []any {
	return []any{
		&User{},
		&AcademicYear{},
		&Subject{},
		&Classroom{},
		&TeachingAssignment{},
		&Component{},
		&Rubric{},
		&Administration{},
		&Supervision{},
		&SupervisionScore{},
	}
}
