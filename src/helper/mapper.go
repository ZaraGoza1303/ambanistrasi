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

func ToComponentResponse(component *models.Component) *dto.ComponentResponse {
	return &dto.ComponentResponse{
		ID:          component.ID,
		Code:        component.Code,
		Name:        component.Name,
		Description: component.Description,
		Category:    string(component.Category),
		Weight:      component.Weight,
		Order:       component.Order,
		IsRequired:  component.IsRequired,
		IsActive:    component.IsActive,
		CreatedAt:   component.CreatedAt,
		UpdatedAt:   component.UpdatedAt,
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
