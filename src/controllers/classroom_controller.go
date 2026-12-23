package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type ClassroomController struct {
	service services.ClassroomService
}

func NewClassroomController(service services.ClassroomService) *ClassroomController {
	return &ClassroomController{service: service}
}

// GetAll godoc
// @Summary Daftar kelas
// @Description Mengambil daftar kelas dengan pagination, pencarian, dan pengurutan. Akses: semua role login.
// @Tags Classrooms
// @Security BearerAuth
// @Produce json
// @Param page query int false "Halaman" default(1)
// @Param limit query int false "Jumlah per halaman (maks 100)" default(10)
// @Param search query string false "Cari nama kelas"
// @Param sort_by query string false "Urutkan: name, is_active, class_level, created_at" default(created_at)
// @Param order query string false "Arah urutan" Enums(asc, desc) default(desc)
// @Success 200 {object} dto.PaginatedResponse[dto.ClassroomResponse] "Berhasil mengambil data kelas"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/classrooms [get]
func (ctl *ClassroomController) GetAll(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendPaginatedResponse("Berhasil mengambil data kelas", data, meta))
}

// GetByID godoc
// @Summary Detail kelas
// @Description Mengambil satu kelas berdasarkan ID. Akses: semua role login.
// @Tags Classrooms
// @Security BearerAuth
// @Produce json
// @Param id path string true "Kelas ID"
// @Success 200 {object} dto.Response{data=dto.ClassroomResponse} "Berhasil mengambil data kelas"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Kelas tidak ditemukan"
// @Router /api/classrooms/{id} [get]
func (ctl *ClassroomController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data kelas", data))
}

// Create godoc
// @Summary Tambah kelas
// @Description Membuat kelas baru pada tingkatan kelas tertentu. Akses: admin.
// @Tags Classrooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateClassroomRequest true "Data kelas"
// @Success 201 {object} dto.Response{data=dto.ClassroomResponse} "Berhasil menambahkan kelas"
// @Failure 400 {object} dto.Response "Validasi request gagal atau tingkatan kelas tidak ditemukan"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/classrooms [post]
func (ctl *ClassroomController) Create(c *gin.Context) {
	var req dto.CreateClassroomRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan kelas", data))
}

// Update godoc
// @Summary Ubah kelas
// @Description Memperbarui kelas secara parsial, termasuk status aktif. Akses: admin.
// @Tags Classrooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Kelas ID"
// @Param request body dto.UpdateClassroomRequest true "Data kelas"
// @Success 200 {object} dto.Response{data=dto.ClassroomResponse} "Berhasil mengubah data kelas"
// @Failure 400 {object} dto.Response "Validasi request gagal atau tingkatan kelas tidak ditemukan"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Kelas tidak ditemukan"
// @Router /api/classrooms/{id} [put]
func (ctl *ClassroomController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateClassroomRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data kelas", data))
}

// Delete godoc
// @Summary Hapus kelas
// @Description Menghapus kelas. Akses: admin.
// @Tags Classrooms
// @Security BearerAuth
// @Produce json
// @Param id path string true "Kelas ID"
// @Success 200 {object} dto.Response "Berhasil menghapus kelas"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Kelas tidak ditemukan"
// @Router /api/classrooms/{id} [delete]
func (ctl *ClassroomController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus kelas", nil))
}
