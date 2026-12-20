package models

// All mengembalikan daftar model untuk AutoMigrate.
func All() []any {
	return []any{
		&User{},
		&SchoolProfile{},
		&AcademicYear{},
		&Subject{},
		&ClassLevel{},
		&Classroom{},
		&TeachingAssignment{},
		&Component{},
		&Rubric{},
		&Administration{},
		&Supervision{},
		&SupervisionScore{},
	}
}
