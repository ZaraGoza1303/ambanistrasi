package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type RubricController struct {
	service services.RubricService
}

func NewRubricController(service services.RubricService) *RubricController {
	return &RubricController{service: service}
}

// GetAll godoc
// @Summary Daftar rubrik
// @Description Mengambil semua rentang skor dan nama predikat (mis. Kurang, Cukup, Baik, Sangat Baik). Akses: semua role login.
// @Tags Rubrics
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.Response{data=[]dto.RubricResponse} "Berhasil mengambil data rubrik"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/rubrics [get]
func (ctl *RubricController) GetAll(c *gin.Context) {
	data, err := ctl.service.GetAll(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data rubrik", data))
}

// GetByID godoc
// @Summary Detail rubrik
// @Description Mengambil satu rubrik berdasarkan ID. Akses: semua role login.
// @Tags Rubrics
// @Security BearerAuth
// @Produce json
// @Param id path string true "Rubrik ID"
// @Success 200 {object} dto.Response{data=dto.RubricResponse} "Berhasil mengambil data rubrik"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Rubrik tidak ditemukan"
// @Router /api/rubrics/{id} [get]
func (ctl *RubricController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data rubrik", data))
}

// Create godoc
// @Summary Tambah rubrik
// @Description Membuat rentang predikat baru. Rentang skor tidak boleh tumpang tindih dengan rubrik aktif lain. Akses: admin.
// @Tags Rubrics
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateRubricRequest true "Data rubrik"
// @Success 201 {object} dto.Response{data=dto.RubricResponse} "Berhasil menambahkan rubrik"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 409 {object} dto.Response "Rentang skor tumpang tindih"
// @Router /api/rubrics [post]
func (ctl *RubricController) Create(c *gin.Context) {
	var req dto.CreateRubricRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan rubrik", data))
}

// Update godoc
// @Summary Ubah rubrik
// @Description Memperbarui nama, rentang skor, predikat, urutan, dan status aktif rubrik. Akses: admin.
// @Tags Rubrics
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Rubrik ID"
// @Param request body dto.UpdateRubricRequest true "Data rubrik"
// @Success 200 {object} dto.Response{data=dto.RubricResponse} "Berhasil mengubah data rubrik"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Rubrik tidak ditemukan"
// @Failure 409 {object} dto.Response "Rentang skor tumpang tindih"
// @Router /api/rubrics/{id} [put]
func (ctl *RubricController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateRubricRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data rubrik", data))
}

// Delete godoc
// @Summary Hapus rubrik
// @Description Menghapus rubrik. Akses: admin.
// @Tags Rubrics
// @Security BearerAuth
// @Produce json
// @Param id path string true "Rubrik ID"
// @Success 200 {object} dto.Response "Berhasil menghapus rubrik"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Rubrik tidak ditemukan"
// @Router /api/rubrics/{id} [delete]
func (ctl *RubricController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus rubrik", nil))
}
