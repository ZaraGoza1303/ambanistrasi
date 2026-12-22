package services

import (
	"context"
	"mime/multipart"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"
)

const (
	schoolLogoDir       = "uploads/school"
	schoolLogoURLPrefix = "/uploads/school"
)

type SchoolProfileService interface {
	Get(ctx context.Context) (*dto.SchoolProfileResponse, error)
	Update(ctx context.Context, req dto.UpdateSchoolProfileRequest) (*dto.SchoolProfileResponse, error)
	UploadLogo(ctx context.Context, file *multipart.FileHeader) (*dto.SchoolProfileResponse, error)
	DeleteLogo(ctx context.Context) (*dto.SchoolProfileResponse, error)
}

type schoolProfileService struct {
	repo repositories.SchoolProfileRepository
}

func NewSchoolProfileService(repo repositories.SchoolProfileRepository) SchoolProfileService {
	return &schoolProfileService{repo: repo}
}

func (s *schoolProfileService) Get(ctx context.Context) (*dto.SchoolProfileResponse, error) {
	profile, err := s.repo.Find(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, helper.NotFound("Profil sekolah belum diatur")
	}

	response := toSchoolProfileResponse(profile)
	return response, nil
}

func (s *schoolProfileService) Update(ctx context.Context, req dto.UpdateSchoolProfileRequest) (*dto.SchoolProfileResponse, error) {
	profile, err := s.repo.Find(ctx)
	if err != nil {
		return nil, err
	}

	isNew := profile == nil
	if isNew {
		profile = &models.SchoolProfile{}
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, helper.BadRequest("Nama sekolah wajib diisi")
	}

	profile.Name = name
	profile.NPSN = strings.TrimSpace(req.NPSN)
	profile.Address = strings.TrimSpace(req.Address)
	profile.Phone = strings.TrimSpace(req.Phone)
	profile.Email = strings.TrimSpace(req.Email)
	profile.Website = strings.TrimSpace(req.Website)
	profile.HeadmasterName = strings.TrimSpace(req.HeadmasterName)
	profile.HeadmasterNIP = strings.TrimSpace(req.HeadmasterNIP)
	profile.Accreditation = strings.TrimSpace(req.Accreditation)

	if isNew {
		err = s.repo.Create(ctx, profile)
	} else {
		err = s.repo.Update(ctx, profile)
	}
	if err != nil {
		return nil, err
	}

	return toSchoolProfileResponse(profile), nil
}

func (s *schoolProfileService) UploadLogo(ctx context.Context, file *multipart.FileHeader) (*dto.SchoolProfileResponse, error) {
	profile, err := s.repo.Find(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, helper.NotFound("Profil sekolah belum diatur")
	}

	newLogoURL, err := saveImageUpload(file, schoolLogoDir, schoolLogoURLPrefix, "logo", "logo")
	if err != nil {
		return nil, err
	}

	oldLogoURL := profile.LogoURL
	profile.LogoURL = newLogoURL
	if err := s.repo.Update(ctx, profile); err != nil {
		deleteImageUpload(newLogoURL, schoolLogoDir, schoolLogoURLPrefix, "logo")
		return nil, err
	}

	deleteImageUpload(oldLogoURL, schoolLogoDir, schoolLogoURLPrefix, "logo")

	return toSchoolProfileResponse(profile), nil
}

func (s *schoolProfileService) DeleteLogo(ctx context.Context) (*dto.SchoolProfileResponse, error) {
	profile, err := s.repo.Find(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, helper.NotFound("Profil sekolah belum diatur")
	}

	oldLogoURL := profile.LogoURL
	if oldLogoURL == "" {
		return toSchoolProfileResponse(profile), nil
	}

	profile.LogoURL = ""
	if err := s.repo.Update(ctx, profile); err != nil {
		return nil, err
	}

	deleteImageUpload(oldLogoURL, schoolLogoDir, schoolLogoURLPrefix, "logo")

	return toSchoolProfileResponse(profile), nil
}

func toSchoolProfileResponse(profile *models.SchoolProfile) *dto.SchoolProfileResponse {
	return &dto.SchoolProfileResponse{
		ID:             profile.ID,
		Name:           profile.Name,
		NPSN:           profile.NPSN,
		Address:        profile.Address,
		Phone:          profile.Phone,
		Email:          profile.Email,
		Website:        profile.Website,
		HeadmasterName: profile.HeadmasterName,
		HeadmasterNIP:  profile.HeadmasterNIP,
		Accreditation:  profile.Accreditation,
		LogoURL:        profile.LogoURL,
		CreatedAt:      profile.CreatedAt,
		UpdatedAt:      profile.UpdatedAt,
	}
}
