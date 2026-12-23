package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type ClassLevelController struct {
	service services.ClassLevelService
}

func NewClassLevelController(service services.ClassLevelService) *ClassLevelController {
	return &ClassLevelController{service: service}
}

// GetAll godoc
// @Summary Daftar tingkatan kelas
// @Description Mengambil semua tingkatan kelas. Akses: semua role login.
// @Tags Class Levels
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dto.Response{data=[]dto.ClassLevelResponse} "Berhasil mengambil data tingkatan kelas"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/class-levels [get]
func (ctl *ClassLevelController) GetAll(c *gin.Context) {
	data, err := ctl.service.GetAll(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data tingkatan kelas", data))
}

// GetByID godoc
// @Summary Detail tingkatan kelas
// @Description Mengambil satu tingkatan kelas berdasarkan ID. Akses: semua role login.
// @Tags Class Levels
// @Security BearerAuth
// @Produce json
// @Param id path string true "Tingkatan kelas ID"
// @Success 200 {object} dto.Response{data=dto.ClassLevelResponse} "Berhasil mengambil data tingkatan kelas"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Tingkatan kelas tidak ditemukan"
// @Router /api/class-levels/{id} [get]
func (ctl *ClassLevelController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data tingkatan kelas", data))
}

// Create godoc
// @Summary Tambah tingkatan kelas
// @Description Membuat tingkatan kelas baru. Akses: admin.
// @Tags Class Levels
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateClassLevelRequest true "Data tingkatan kelas"
// @Success 201 {object} dto.Response{data=dto.ClassLevelResponse} "Berhasil menambahkan tingkatan kelas"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 409 {object} dto.Response "Nama tingkatan kelas sudah digunakan"
// @Router /api/class-levels [post]
func (ctl *ClassLevelController) Create(c *gin.Context) {
	var req dto.CreateClassLevelRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan tingkatan kelas", data))
}

// Update godoc
// @Summary Ubah tingkatan kelas
// @Description Memperbarui tingkatan kelas secara parsial. Akses: admin.
// @Tags Class Levels
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Tingkatan kelas ID"
// @Param request body dto.UpdateClassLevelRequest true "Data tingkatan kelas"
// @Success 200 {object} dto.Response{data=dto.ClassLevelResponse} "Berhasil mengubah data tingkatan kelas"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tingkatan kelas tidak ditemukan"
// @Failure 409 {object} dto.Response "Nama tingkatan kelas sudah digunakan"
// @Router /api/class-levels/{id} [put]
func (ctl *ClassLevelController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateClassLevelRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data tingkatan kelas", data))
}

// Delete godoc
// @Summary Hapus tingkatan kelas
// @Description Menghapus tingkatan kelas yang tidak dipakai kelas. Akses: admin.
// @Tags Class Levels
// @Security BearerAuth
// @Produce json
// @Param id path string true "Tingkatan kelas ID"
// @Success 200 {object} dto.Response "Berhasil menghapus tingkatan kelas"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Tingkatan kelas tidak ditemukan"
// @Failure 409 {object} dto.Response "Tingkatan kelas masih digunakan oleh kelas"
// @Router /api/class-levels/{id} [delete]
func (ctl *ClassLevelController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus tingkatan kelas", nil))
}
