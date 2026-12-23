package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type ComponentController struct {
	service services.ComponentService
}

func NewComponentController(service services.ComponentService) *ComponentController {
	return &ComponentController{service: service}
}

// GetAll godoc
// @Summary Daftar komponen
// @Description Mengambil daftar komponen administrasi/supervisi dengan pagination, pencarian, dan pengurutan. Akses: semua role login.
// @Tags Components
// @Security BearerAuth
// @Produce json
// @Param page query int false "Halaman" default(1)
// @Param limit query int false "Jumlah per halaman (maks 100)" default(10)
// @Param search query string false "Cari kode, nama, atau deskripsi"
// @Param sort_by query string false "Urutkan: code, name, category, weight, order, is_active, created_at, updated_at"
// @Param order query string false "Arah urutan" Enums(asc, desc) default(desc)
// @Success 200 {object} dto.PaginatedResponse[dto.ComponentResponse] "Berhasil mengambil data komponen"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Router /api/components [get]
func (ctl *ComponentController) GetAll(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendPaginatedResponse("Berhasil mengambil data komponen", data, meta))
}

// GetByID godoc
// @Summary Detail komponen
// @Description Mengambil satu komponen berdasarkan ID. Akses: semua role login.
// @Tags Components
// @Security BearerAuth
// @Produce json
// @Param id path string true "Komponen ID"
// @Success 200 {object} dto.Response{data=dto.ComponentResponse} "Berhasil mengambil data komponen"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 404 {object} dto.Response "Komponen tidak ditemukan"
// @Router /api/components/{id} [get]
func (ctl *ComponentController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data komponen", data))
}

// Create godoc
// @Summary Tambah komponen
// @Description Membuat komponen baru. Scope (per_guru/per_mapel/per_kelas) menentukan pengulangan slot administrasi dan tidak bisa diubah setelah dibuat. Akses: admin.
// @Tags Components
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateComponentRequest true "Data komponen"
// @Success 201 {object} dto.Response{data=dto.ComponentResponse} "Berhasil menambahkan komponen"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 409 {object} dto.Response "Kode komponen sudah digunakan"
// @Router /api/components [post]
func (ctl *ComponentController) Create(c *gin.Context) {
	var req dto.CreateComponentRequest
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

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan komponen", data))
}

// Update godoc
// @Summary Ubah komponen
// @Description Memperbarui nama, kategori, bobot, urutan, dan status aktif komponen. Akses: admin.
// @Tags Components
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Komponen ID"
// @Param request body dto.UpdateComponentRequest true "Data komponen"
// @Success 200 {object} dto.Response{data=dto.ComponentResponse} "Berhasil mengubah data komponen"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Komponen tidak ditemukan"
// @Failure 409 {object} dto.Response "Kode komponen sudah digunakan"
// @Router /api/components/{id} [put]
func (ctl *ComponentController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateComponentRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data komponen", data))
}

// Delete godoc
// @Summary Hapus komponen
// @Description Menghapus komponen. Akses: admin.
// @Tags Components
// @Security BearerAuth
// @Produce json
// @Param id path string true "Komponen ID"
// @Success 200 {object} dto.Response "Berhasil menghapus komponen"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Komponen tidak ditemukan"
// @Router /api/components/{id} [delete]
func (ctl *ComponentController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus komponen", nil))
}

// Reorder godoc
// @Summary Atur urutan komponen
// @Description Menyusun ulang komponen sesuai urutan ID pada array; order ditulis 0..n-1 dalam satu transaksi. Akses: admin.
// @Tags Components
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.ReorderComponentRequest true "Daftar ID komponen sesuai urutan baru"
// @Success 200 {object} dto.Response "Berhasil mengubah urutan komponen"
// @Failure 400 {object} dto.Response "Validasi request gagal atau ID duplikat"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Komponen tidak ditemukan"
// @Router /api/components/reorder [patch]
func (ctl *ComponentController) Reorder(c *gin.Context) {
	var req dto.ReorderComponentRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	if err := ctl.service.Reorder(c.Request.Context(), req.IDs); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah urutan komponen", nil))
}
