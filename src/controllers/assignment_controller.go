package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type AssignmentController struct {
	service services.AssignmentService
}

func NewAssignmentController(service services.AssignmentService) *AssignmentController {
	return &AssignmentController{service: service}
}

// GetAll godoc
// @Summary Daftar penugasan guru
// @Description Mengambil daftar penugasan (tahun ajaran + guru + mapel + kelas). Akses: semua role login.
// @Tags Assignments
// @Security BearerAuth
// @Produce json
// @Param page query int false "Halaman" default(1)
// @Param limit query int false "Jumlah per halaman (maks 100)" default(10)
// @Param search query string false "Cari nama guru, mata pelajaran, atau kelas"
// @Param sort_by query string false "Urutkan: status, created_at, updated_at" default(created_at)
// @Param order query string false "Arah urutan" Enums(asc, desc) default(desc)
// @Success 200 {object} dto.PaginatedResponse[dto.AssignmentResponse] "Berhasil mengambil data penugasan"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/assignments [get]
func (ctl *AssignmentController) GetAll(c *gin.Context) {
	var query dto.PaginationQuery
	if err := helper.BindQuery(c, &query); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}
	query.HandleAbnormal()

	data, meta, err := ctl.service.GetAll(c.Request.Context(), query)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendPaginatedResponse("Berhasil mengambil data penugasan", data, meta))
}

// GetByID godoc
// @Summary Detail penugasan
// @Description Mengambil satu penugasan berdasarkan ID. Akses: semua role login.
// @Tags Assignments
// @Security BearerAuth
// @Produce json
// @Param id path string true "Penugasan ID"
// @Success 200 {object} dto.Response{data=dto.AssignmentResponse} "Berhasil mengambil data penugasan"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Penugasan tidak ditemukan"
// @Router /api/assignments/{id} [get]
func (ctl *AssignmentController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data penugasan", data))
}

// GetByTeacher godoc
// @Summary Penugasan per guru
// @Description Mengambil semua penugasan milik satu guru. Akses: semua role login.
// @Tags Assignments
// @Security BearerAuth
// @Produce json
// @Param teacherId path string true "Guru ID"
// @Success 200 {object} dto.Response{data=[]dto.AssignmentResponse} "Berhasil mengambil data penugasan guru"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/assignments/teacher/{teacherId} [get]
func (ctl *AssignmentController) GetByTeacher(c *gin.Context) {
	teacherID, err := helper.ParseUUIDParam(c, "teacherId")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.GetByTeacher(c.Request.Context(), teacherID)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data penugasan guru", data))
}

// Create godoc
// @Summary Tambah penugasan
// @Description Membuat penugasan guru. Otomatis membuat slot checklist administrasi kosong sesuai scope komponen aktif: per_guru/per_mapel tidak duplikat, per_kelas per penugasan. Akses: admin.
// @Tags Assignments
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateAssignmentRequest true "Data penugasan"
// @Success 201 {object} dto.Response{data=dto.AssignmentResponse} "Berhasil menambahkan penugasan"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tahun ajaran, guru, mapel, atau kelas tidak ditemukan"
// @Failure 409 {object} dto.Response "Penugasan sudah ada"
// @Router /api/assignments [post]
func (ctl *AssignmentController) Create(c *gin.Context) {
	var req dto.CreateAssignmentRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan penugasan", data))
}

// Update godoc
// @Summary Ubah penugasan
// @Description Memperbarui penugasan secara parsial, termasuk status active/inactive. Akses: admin.
// @Tags Assignments
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Penugasan ID"
// @Param request body dto.UpdateAssignmentRequest true "Data penugasan"
// @Success 200 {object} dto.Response{data=dto.AssignmentResponse} "Berhasil mengubah data penugasan"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Penugasan, tahun ajaran, guru, mapel, atau kelas tidak ditemukan"
// @Failure 409 {object} dto.Response "Penugasan sudah ada"
// @Router /api/assignments/{id} [put]
func (ctl *AssignmentController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateAssignmentRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data penugasan", data))
}

// Delete godoc
// @Summary Hapus penugasan
// @Description Menghapus penugasan beserta slot checklist administrasinya. Akses: admin.
// @Tags Assignments
// @Security BearerAuth
// @Produce json
// @Param id path string true "Penugasan ID"
// @Success 200 {object} dto.Response "Berhasil menghapus penugasan"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Penugasan tidak ditemukan"
// @Router /api/assignments/{id} [delete]
func (ctl *AssignmentController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus penugasan", nil))
}
