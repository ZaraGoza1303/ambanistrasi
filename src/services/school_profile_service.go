package services

import (
	"context"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/models"
	"ambanistrasi/src/repositories"

	"github.com/google/uuid"
)

const (
	maxSchoolLogoSize   = 2 << 20 // 2 MB
	schoolLogoDir       = "uploads/school"
	schoolLogoURLPrefix = "/uploads/school"
)

var schoolLogoExtByType = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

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

	response := toSchoolProfileResponse(profile)
	return response, nil
}

func (s *schoolProfileService) UploadLogo(ctx context.Context, file *multipart.FileHeader) (*dto.SchoolProfileResponse, error) {
	profile, err := s.repo.Find(ctx)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, helper.NotFound("Profil sekolah belum diatur")
	}

	newLogoURL, err := saveSchoolLogo(file)
	if err != nil {
		return nil, err
	}

	oldLogoURL := profile.LogoURL
	profile.LogoURL = newLogoURL
	if err := s.repo.Update(ctx, profile); err != nil {
		deleteSchoolLogoFile(newLogoURL)
		return nil, err
	}

	deleteSchoolLogoFile(oldLogoURL)

	response := toSchoolProfileResponse(profile)
	return response, nil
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

	deleteSchoolLogoFile(oldLogoURL)

	response := toSchoolProfileResponse(profile)
	return response, nil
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

func saveSchoolLogo(file *multipart.FileHeader) (string, error) {
	if file == nil {
		return "", helper.BadRequest("File logo wajib diunggah")
	}
	if file.Size <= 0 {
		return "", helper.BadRequest("File logo kosong")
	}
	if file.Size > maxSchoolLogoSize {
		return "", helper.BadRequest("Ukuran logo maksimal 2 MB")
	}

	src, err := file.Open()
	if err != nil {
		return "", helper.Internal("Gagal membuka file logo").WithErr(err)
	}
	defer src.Close()

	header := make([]byte, 512)
	n, err := src.Read(header)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", helper.Internal("Gagal membaca file logo").WithErr(err)
	}

	ext, ok := schoolLogoExtByType[http.DetectContentType(header[:n])]
	if !ok {
		return "", helper.BadRequest("Format logo harus JPG, PNG, atau WEBP")
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", helper.Internal("Gagal membaca file logo").WithErr(err)
	}

	if err := os.MkdirAll(schoolLogoDir, 0o755); err != nil {
		return "", helper.Internal("Gagal menyiapkan folder logo").WithErr(err)
	}

	name := "logo-" + uuid.NewString() + ext
	path := filepath.Join(schoolLogoDir, name)

	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", helper.Internal("Gagal menyimpan logo").WithErr(err)
	}

	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		_ = os.Remove(path)
		return "", helper.Internal("Gagal menyimpan logo").WithErr(err)
	}

	if err := dst.Close(); err != nil {
		_ = os.Remove(path)
		return "", helper.Internal("Gagal menyimpan logo").WithErr(err)
	}

	return schoolLogoURLPrefix + "/" + name, nil
}

func deleteSchoolLogoFile(logoURL string) {
	prefix := schoolLogoURLPrefix + "/"
	if !strings.HasPrefix(logoURL, prefix) {
		return
	}

	name := filepath.Base(strings.TrimPrefix(logoURL, prefix))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return
	}

	path := filepath.Join(schoolLogoDir, name)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("[WARN] gagal menghapus logo %s: %v", path, err)
	}
}
