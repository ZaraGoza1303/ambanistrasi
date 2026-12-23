package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type SupervisionController struct {
	service services.SupervisionService
}

func NewSupervisionController(service services.SupervisionService) *SupervisionController {
	return &SupervisionController{service: service}
}

// GetAll godoc
// @Summary Daftar supervisi
// @Description Mengambil daftar supervisi dengan pagination. Akses: guru, supervisor, admin. Guru hanya boleh melihat supervisi miliknya sendiri.
// @Tags Supervisions
// @Security BearerAuth
// @Produce json
// @Param page query int false "Halaman" default(1)
// @Param limit query int false "Jumlah per halaman (maks 100)" default(10)
// @Param search query string false "Pencarian"
// @Param sort_by query string false "Kolom pengurutan"
// @Param order query string false "Arah urutan" Enums(asc, desc) default(desc)
// @Success 200 {object} dto.PaginatedResponse[dto.SupervisionResponse] "Berhasil mengambil data supervisi"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Role tidak diizinkan"
// @Router /api/supervisions [get]
func (ctl *SupervisionController) GetAll(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendPaginatedResponse("Berhasil mengambil data supervisi", data, meta))
}

// GetByID godoc
// @Summary Detail supervisi
// @Description Mengambil satu supervisi beserta skor komponennya. Akses: guru, supervisor, admin. Guru hanya boleh melihat miliknya sendiri.
// @Tags Supervisions
// @Security BearerAuth
// @Produce json
// @Param id path string true "Supervisi ID"
// @Success 200 {object} dto.Response{data=dto.SupervisionResponse} "Berhasil mengambil data supervisi"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Role tidak diizinkan atau bukan data sendiri"
// @Failure 404 {object} dto.Response "Supervisi tidak ditemukan"
// @Router /api/supervisions/{id} [get]
func (ctl *SupervisionController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data supervisi", data))
}

// Create godoc
// @Summary Tambah supervisi
// @Description Membuat jadwal supervisi untuk seorang guru. Supervisor diambil dari token yang login. Akses: supervisor, admin.
// @Tags Supervisions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateSupervisionRequest true "Data supervisi"
// @Success 201 {object} dto.Response{data=dto.SupervisionResponse} "Berhasil menambahkan supervisi"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan supervisor/admin"
// @Router /api/supervisions [post]
func (ctl *SupervisionController) Create(c *gin.Context) {
	supervisorID, ok := helper.GetUserID(c)
	if !ok {
		appErr := helper.Unauthorized("Unauthorized")
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.CreateSupervisionRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Create(c.Request.Context(), supervisorID, req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusCreated, dto.SendSuccessfulResponse("Berhasil menambahkan supervisi", data))
}

// Update godoc
// @Summary Ubah supervisi
// @Description Memperbarui tanggal atau catatan supervisi yang belum difinalisasi. Akses: supervisor, admin.
// @Tags Supervisions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Supervisi ID"
// @Param request body dto.UpdateSupervisionRequest true "Data supervisi"
// @Success 200 {object} dto.Response{data=dto.SupervisionResponse} "Berhasil mengubah data supervisi"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan supervisor/admin"
// @Failure 404 {object} dto.Response "Supervisi tidak ditemukan"
// @Router /api/supervisions/{id} [put]
func (ctl *SupervisionController) Update(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.UpdateSupervisionRequest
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengubah data supervisi", data))
}

// Delete godoc
// @Summary Hapus supervisi
// @Description Menghapus supervisi. Akses: admin.
// @Tags Supervisions
// @Security BearerAuth
// @Produce json
// @Param id path string true "Supervisi ID"
// @Success 200 {object} dto.Response "Berhasil menghapus supervisi"
// @Failure 400 {object} dto.Response "Format ID tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Supervisi tidak ditemukan"
// @Router /api/supervisions/{id} [delete]
func (ctl *SupervisionController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus supervisi", nil))
}

// SaveScore godoc
// @Summary Simpan skor komponen supervisi
// @Description Menyimpan atau memperbarui skor satu komponen pada supervisi. Akses: supervisor, admin.
// @Tags Supervisions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Supervisi ID"
// @Param request body dto.SupervisionScoreRequest true "Skor komponen"
// @Success 200 {object} dto.Response "Berhasil menyimpan skor supervisi"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan supervisor/admin"
// @Failure 404 {object} dto.Response "Supervisi atau komponen tidak ditemukan"
// @Router /api/supervisions/{id}/scores [put]
func (ctl *SupervisionController) SaveScore(c *gin.Context) {
	supervisionID, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.SupervisionScoreRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	if err := ctl.service.SaveScore(c.Request.Context(), supervisionID, req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menyimpan skor supervisi", nil))
}

// Finalize godoc
// @Summary Finalisasi supervisi
// @Description Menghitung skor akhir (SUM score / SUM weight komponen yang dinilai * 100), mencocokkan predikat rubrik, mengunci data, dan menyimpan snapshot. Akses: admin saja.
// @Tags Supervisions
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Supervisi ID"
// @Param request body dto.FinalizeSupervisionRequest true "Catatan finalisasi"
// @Success 200 {object} dto.Response{data=dto.SupervisionResponse} "Berhasil memfinalisasi supervisi"
// @Failure 400 {object} dto.Response "Validasi gagal atau total bobot 0"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Failure 404 {object} dto.Response "Supervisi tidak ditemukan"
// @Failure 409 {object} dto.Response "Supervisi sudah difinalisasi"
// @Router /api/supervisions/{id}/finalize [patch]
func (ctl *SupervisionController) Finalize(c *gin.Context) {
	supervisionID, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.FinalizeSupervisionRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Finalize(c.Request.Context(), supervisionID, req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil memfinalisasi supervisi", data))
}
