package helper

import (
	"ambanistrasi/src/dto"
	"ambanistrasi/src/models"
)

func ToAcademicYearResponse(year *models.AcademicYear) *dto.AcademicYearResponse {
	return &dto.AcademicYearResponse{
		ID:        year.ID,
		Name:      year.Name,
		Semester:  string(year.Semester),
		StartDate: year.StartDate,
		EndDate:   year.EndDate,
		IsActive:  year.IsActive,
		CreatedAt: year.CreatedAt,
		UpdatedAt: year.UpdatedAt,
	}
}

func ToSubjectResponse(subject *models.Subject) *dto.SubjectResponse {
	return &dto.SubjectResponse{
		ID:          subject.ID,
		Code:        subject.Code,
		Name:        subject.Name,
		Description: subject.Description,
		IsActive:    subject.IsActive,
		CreatedAt:   subject.CreatedAt,
		UpdatedAt:   subject.UpdatedAt,
	}
}

func ToClassroomResponse(classroom *models.Classroom) *dto.ClassroomResponse {
	return &dto.ClassroomResponse{
		ID:                classroom.ID,
		Name:              classroom.Name,
		ClassLevelID:      classroom.ClassLevelID,
		Level:             classroom.ClassLevel.Name,
		Major:             classroom.Major,
		HomeroomTeacherID: classroom.HomeroomTeacherID,
		IsActive:          classroom.IsActive,
		CreatedAt:         classroom.CreatedAt,
		UpdatedAt:         classroom.UpdatedAt,
	}
}

func ToAssignmentResponse(assignment *models.TeachingAssignment) *dto.AssignmentResponse {
	return &dto.AssignmentResponse{
		ID:             assignment.ID,
		AcademicYearID: assignment.AcademicYearID,
		TeacherID:      assignment.TeacherID,
		SubjectID:      assignment.SubjectID,
		ClassroomID:    assignment.ClassroomID,
		Status:         string(assignment.Status),
		CreatedAt:      assignment.CreatedAt,
		UpdatedAt:      assignment.UpdatedAt,
	}
}

func ToComponentResponse(component *models.Component) *dto.ComponentResponse {
	return &dto.ComponentResponse{
		ID:          component.ID,
		Code:        component.Code,
		Name:        component.Name,
		Description: component.Description,
		Category:    string(component.Category),
		Scope:       string(component.Scope),
		Weight:      component.Weight,
		Order:       component.Order,
		IsRequired:  component.IsRequired,
		IsActive:    component.IsActive,
		CreatedAt:   component.CreatedAt,
		UpdatedAt:   component.UpdatedAt,
	}
}

func ToAdministrationResponse(administration *models.Administration) *dto.AdministrationResponse {
	return &dto.AdministrationResponse{
		ID:             administration.ID,
		AssignmentID:   administration.AssignmentID,
		AcademicYearID: administration.AcademicYearID,
		TeacherID:      administration.TeacherID,
		SubjectID:      administration.SubjectID,
		ComponentID:    administration.ComponentID,
		Status:         string(administration.Status),
		FileURL:        administration.FileURL,
		FileName:       administration.FileName,
		FileSize:       administration.FileSize,
		Version:        administration.Version,
		Note:           administration.Note,
		SubmittedAt:    administration.SubmittedAt,
		ReviewedBy:     administration.ReviewedBy,
		ReviewedAt:     administration.ReviewedAt,
		ReviewNote:     administration.ReviewNote,
		CreatedAt:      administration.CreatedAt,
		UpdatedAt:      administration.UpdatedAt,
	}
}

func ToRubricResponse(rubric *models.Rubric) *dto.RubricResponse {
	return &dto.RubricResponse{
		ID:          rubric.ID,
		Name:        rubric.Name,
		MinScore:    rubric.MinScore,
		MaxScore:    rubric.MaxScore,
		Predicate:   rubric.Predicate,
		Description: rubric.Description,
		Order:       rubric.Order,
		IsActive:    rubric.IsActive,
		CreatedAt:   rubric.CreatedAt,
		UpdatedAt:   rubric.UpdatedAt,
	}
}

func ToUserResponse(user *models.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        string(user.Role),
		NIP:         user.NIP,
		Phone:       user.Phone,
		AvatarURL:   user.AvatarURL,
		IsActive:    user.IsActive,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}
