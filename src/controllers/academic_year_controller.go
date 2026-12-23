package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type AcademicYearController struct {
	service services.AcademicYearService
}

func NewAcademicYearController(service services.AcademicYearService) *AcademicYearController {
	return &AcademicYearController{service: service}
}

// GetAll godoc
// @Summary Daftar tahun ajaran
// @Description Mengambil semua tahun ajaran; yang aktif tampil paling atas. Akses: semua role login.
// @Tags Academic Years
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.Response{data=[]dto.AcademicYearResponse} "Berhasil mengambil data tahun ajaran"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/academic-years [get]
func (ctl *AcademicYearController) GetAll(c *gin.Context) {
	data, err := ctl.service.GetAll(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data tahun ajaran", data))
}

// GetByID godoc
// @Summary Detail tahun ajaran
// @Description Mengambil satu tahun ajaran berdasarkan ID. Akses: semua role login.
// @Tags Academic Years
// @Security BearerAuth
// @Produce json
// @Param id path string true "Tahun ajaran ID"
// @Success 200 {object} dto.Response{data=dto.AcademicYearResponse} "Berhasil mengambil data tahun ajaran"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Tahun ajaran tidak ditemukan"
// @Router /api/academic-years/{id} [get]
func (ctl *AcademicYearController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data tahun ajaran", data))
}

// Create godoc
// @Summary Tambah tahun ajaran
// @Description Membuat tahun ajaran + semester baru (contoh: 2026/2027 Ganjil), nonaktif secara default. Akses: admin.
// @Tags Academic Years
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateAcademicYearRequest true "Data tahun ajaran"
// @Success 201 {object} dto.Response{data=dto.AcademicYearResponse} "Berhasil menambahkan tahun ajaran"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 409 {object} dto.Response "Tahun ajaran dan semester sudah ada"
// @Router /api/academic-years [post]
func (ctl *AcademicYearController) Create(c *gin.Context) {
	var req dto.CreateAcademicYearRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Create(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan tahun ajaran", data))
}

// Update godoc
// @Summary Ubah tahun ajaran
// @Description Memperbarui nama, semester, atau tanggal tahun ajaran. Akses: admin.
// @Tags Academic Years
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Tahun ajaran ID"
// @Param request body dto.UpdateAcademicYearRequest true "Data tahun ajaran"
// @Success 200 {object} dto.Response{data=dto.AcademicYearResponse} "Berhasil mengubah data tahun ajaran"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tahun ajaran tidak ditemukan"
// @Failure 409 {object} dto.Response "Tahun ajaran dan semester sudah ada"
// @Router /api/academic-years/{id} [put]
func (ctl *AcademicYearController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateAcademicYearRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Update(c.Request.Context(), id, req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data tahun ajaran", data))
}

// Delete godoc
// @Summary Hapus tahun ajaran
// @Description Menghapus tahun ajaran nonaktif. Tahun ajaran aktif tidak bisa dihapus. Akses: admin.
// @Tags Academic Years
// @Security BearerAuth
// @Produce json
// @Param id path string true "Tahun ajaran ID"
// @Success 200 {object} dto.Response "Berhasil menghapus tahun ajaran"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tahun ajaran tidak ditemukan"
// @Failure 409 {object} dto.Response "Tahun ajaran aktif tidak dapat dihapus"
// @Router /api/academic-years/{id} [delete]
func (ctl *AcademicYearController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus tahun ajaran", nil))
}

// SetActive godoc
// @Summary Aktifkan semester berjalan
// @Description Mengaktifkan satu tahun ajaran + semester; tahun ajaran lain otomatis dinonaktifkan. Akses: admin.
// @Tags Academic Years
// @Security BearerAuth
// @Produce json
// @Param id path string true "Tahun ajaran ID"
// @Success 200 {object} dto.Response "Berhasil mengaktifkan tahun ajaran"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tahun ajaran tidak ditemukan"
// @Router /api/academic-years/{id}/activate [patch]
func (ctl *AcademicYearController) SetActive(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	if err := ctl.service.SetActive(c.Request.Context(), id); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengaktifkan tahun ajaran", nil))
}
