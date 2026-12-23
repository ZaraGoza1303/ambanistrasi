package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type AdministrationController struct {
	service services.AdministrationService
}

func NewAdministrationController(service services.AdministrationService) *AdministrationController {
	return &AdministrationController{service: service}
}

// GetByAssignment godoc
// @Summary Checklist administrasi per penugasan
// @Description Mengambil daftar slot administrasi untuk satu penugasan. Akses: guru, supervisor, admin. Guru hanya boleh melihat miliknya sendiri.
// @Tags Administrations
// @Security BearerAuth
// @Produce json
// @Param assignmentId path string true "Penugasan ID"
// @Success 200 {object} dto.Response{data=[]dto.AdministrationResponse} "Berhasil mengambil checklist administrasi"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Role tidak diizinkan atau bukan penugasan sendiri"
// @Router /api/administrations/assignment/{assignmentId} [get]
func (ctl *AdministrationController) GetByAssignment(c *gin.Context) {
	assignmentID, err := helper.ParseUUIDParam(c, "assignmentId")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.GetByAssignment(c.Request.Context(), assignmentID)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil checklist administrasi", data))
}

// GetByID godoc
// @Summary Detail administrasi
// @Description Mengambil satu slot administrasi berdasarkan ID. Akses: guru, supervisor, admin. Guru hanya boleh melihat miliknya sendiri.
// @Tags Administrations
// @Security BearerAuth
// @Produce json
// @Param id path string true "Administrasi ID"
// @Success 200 {object} dto.Response{data=dto.AdministrationResponse} "Berhasil mengambil data administrasi"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Role tidak diizinkan atau bukan data sendiri"
// @Failure 404 {object} dto.Response "Administrasi tidak ditemukan"
// @Router /api/administrations/{id} [get]
func (ctl *AdministrationController) GetByID(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.GetByID(c.Request.Context(), id)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data administrasi", data))
}

// Submit godoc
// @Summary Unggah/submit administrasi
// @Description Mengisi file administrasi. Guru hanya boleh submit untuk penugasan miliknya sendiri; upload ulang saat status draft/revision menaikkan version. Akses: guru, admin.
// @Tags Administrations
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.SubmitAdministrationRequest true "Data file administrasi"
// @Success 200 {object} dto.Response{data=dto.AdministrationResponse} "Berhasil mengirim administrasi"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Role tidak diizinkan atau bukan penugasan sendiri"
// @Failure 404 {object} dto.Response "Slot administrasi tidak ditemukan"
// @Router /api/administrations [post]
func (ctl *AdministrationController) Submit(c *gin.Context) {
	var req dto.SubmitAdministrationRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Submit(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengirim administrasi", data))
}

// Review godoc
// @Summary Review administrasi
// @Description Menyetujui atau meminta revisi administrasi yang sudah disubmit. Akses: supervisor, admin.
// @Tags Administrations
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Administrasi ID"
// @Param request body dto.ReviewAdministrationRequest true "Hasil review"
// @Success 200 {object} dto.Response{data=dto.AdministrationResponse} "Berhasil meninjau administrasi"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan supervisor/admin"
// @Failure 404 {object} dto.Response "Administrasi tidak ditemukan"
// @Router /api/administrations/{id}/review [patch]
func (ctl *AdministrationController) Review(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	reviewerID, ok := helper.GetUserID(c)
	if !ok {
		appErr := helper.Unauthorized("Unauthorized")
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.ReviewAdministrationRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Review(c.Request.Context(), id, reviewerID, req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil meninjau administrasi", data))
}

// Delete godoc
// @Summary Hapus administrasi
// @Description Menghapus slot administrasi. Akses: admin.
// @Tags Administrations
// @Security BearerAuth
// @Produce json
// @Param id path string true "Administrasi ID"
// @Success 200 {object} dto.Response "Berhasil menghapus administrasi"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Administrasi tidak ditemukan"
// @Router /api/administrations/{id} [delete]
func (ctl *AdministrationController) Delete(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	if err := ctl.service.Delete(c.Request.Context(), id); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus administrasi", nil))
}
