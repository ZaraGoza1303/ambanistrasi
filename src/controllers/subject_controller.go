package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type SubjectController struct {
	service services.SubjectService
}

func NewSubjectController(service services.SubjectService) *SubjectController {
	return &SubjectController{service: service}
}

// GetAll godoc
// @Summary Daftar mata pelajaran
// @Description Mengambil daftar mata pelajaran dengan pagination, pencarian, dan pengurutan. Akses: semua role login.
// @Tags Subjects
// @Security BearerAuth
// @Produce json
// @Param page query int false "Halaman" default(1)
// @Param limit query int false "Jumlah per halaman (maks 100)" default(10)
// @Param search query string false "Cari kode, nama, atau deskripsi"
// @Param sort_by query string false "Urutkan: code, name, is_active, created_at, updated_at"
// @Param order query string false "Arah urutan" Enums(asc, desc) default(desc)
// @Success 200 {object} dto.PaginatedResponse[dto.SubjectResponse] "Berhasil mengambil data mata pelajaran"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/subjects [get]
func (ctl *SubjectController) GetAll(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendPaginatedResponse("Berhasil mengambil data mata pelajaran", data, meta))
}

// GetByID godoc
// @Summary Detail mata pelajaran
// @Description Mengambil satu mata pelajaran berdasarkan ID. Akses: semua role login.
// @Tags Subjects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Mata pelajaran ID"
// @Success 200 {object} dto.Response{data=dto.SubjectResponse} "Berhasil mengambil data mata pelajaran"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Mata pelajaran tidak ditemukan"
// @Router /api/subjects/{id} [get]
func (ctl *SubjectController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data mata pelajaran", data))
}

// Create godoc
// @Summary Tambah mata pelajaran
// @Description Membuat mata pelajaran baru. Akses: admin.
// @Tags Subjects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateSubjectRequest true "Data mata pelajaran"
// @Success 201 {object} dto.Response{data=dto.SubjectResponse} "Berhasil menambahkan mata pelajaran"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 409 {object} dto.Response "Kode mata pelajaran sudah digunakan"
// @Router /api/subjects [post]
func (ctl *SubjectController) Create(c *gin.Context) {
	var req dto.CreateSubjectRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan mata pelajaran", data))
}

// Update godoc
// @Summary Ubah mata pelajaran
// @Description Memperbarui data mata pelajaran secara parsial. Akses: admin.
// @Tags Subjects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Mata pelajaran ID"
// @Param request body dto.UpdateSubjectRequest true "Data mata pelajaran"
// @Success 200 {object} dto.Response{data=dto.SubjectResponse} "Berhasil mengubah data mata pelajaran"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Mata pelajaran tidak ditemukan"
// @Failure 409 {object} dto.Response "Kode mata pelajaran sudah digunakan"
// @Router /api/subjects/{id} [put]
func (ctl *SubjectController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateSubjectRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data mata pelajaran", data))
}

// Delete godoc
// @Summary Hapus mata pelajaran
// @Description Menghapus mata pelajaran. Akses: admin.
// @Tags Subjects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Mata pelajaran ID"
// @Success 200 {object} dto.Response "Berhasil menghapus mata pelajaran"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Mata pelajaran tidak ditemukan"
// @Router /api/subjects/{id} [delete]
func (ctl *SubjectController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus mata pelajaran", nil))
}
