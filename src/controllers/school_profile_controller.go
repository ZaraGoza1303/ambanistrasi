package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type SchoolProfileController struct {
	service services.SchoolProfileService
}

func NewSchoolProfileController(service services.SchoolProfileService) *SchoolProfileController {
	return &SchoolProfileController{service: service}
}

// Get godoc
// @Summary Ambil profil sekolah
// @Description Mengambil profil sekolah. Endpoint ini publik, tidak memerlukan token.
// @Tags School Profile
// @Produce json
// @Success 200 {object} dto.Response{data=dto.SchoolProfileResponse} "Berhasil mengambil profil sekolah"
// @Failure 404 {object} dto.Response "Profil sekolah belum diatur"
// @Router /api/school [get]
func (ctl *SchoolProfileController) Get(c *gin.Context) {
	data, err := ctl.service.Get(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil profil sekolah", data))
}

// Update godoc
// @Summary Ubah profil sekolah
// @Description Memperbarui data profil sekolah. Akses: admin.
// @Tags School Profile
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.UpdateSchoolProfileRequest true "Data profil sekolah"
// @Success 200 {object} dto.Response{data=dto.SchoolProfileResponse} "Profil sekolah berhasil diperbarui"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/school [put]
func (ctl *SchoolProfileController) Update(c *gin.Context) {
	var req dto.UpdateSchoolProfileRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Update(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Profil sekolah berhasil diperbarui", data))
}

// UploadLogo godoc
// @Summary Unggah logo sekolah
// @Description Mengganti logo sekolah. File JPG/PNG/WEBP maksimal 2 MB. Akses: admin.
// @Tags School Profile
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param logo formData file true "File logo"
// @Success 200 {object} dto.Response{data=dto.SchoolProfileResponse} "Logo sekolah berhasil diperbarui"
// @Failure 400 {object} dto.Response "File tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Profil sekolah belum diatur"
// @Router /api/school/logo [post]
func (ctl *SchoolProfileController) UploadLogo(c *gin.Context) {
	file, err := c.FormFile("logo")
	if err != nil {
		appErr := helper.ToAppError(helper.BadRequest("File logo wajib diunggah"))
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.UploadLogo(c.Request.Context(), file)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Logo sekolah berhasil diperbarui", data))
}

// DeleteLogo godoc
// @Summary Hapus logo sekolah
// @Description Menghapus logo sekolah. Akses: admin.
// @Tags School Profile
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.Response{data=dto.SchoolProfileResponse} "Logo sekolah berhasil dihapus"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Profil sekolah belum diatur"
// @Router /api/school/logo [delete]
func (ctl *SchoolProfileController) DeleteLogo(c *gin.Context) {
	data, err := ctl.service.DeleteLogo(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Logo sekolah berhasil dihapus", data))
}
