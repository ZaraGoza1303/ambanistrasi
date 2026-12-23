package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type ReportController struct {
	service services.ReportService
}

func NewReportController(service services.ReportService) *ReportController {
	return &ReportController{service: service}
}

// RecapAdministration godoc
// @Summary Rekap administrasi
// @Description Mengambil rekap kelengkapan administrasi guru. Akses: admin.
// @Tags Reports
// @Security BearerAuth
// @Produce json
// @Param academic_year_id query string false "Filter tahun ajaran"
// @Param classroom_id query string false "Filter kelas"
// @Param teacher_id query string false "Filter guru"
// @Success 200 {object} dto.Response{data=[]dto.AdministrationRecapItem} "Berhasil mengambil rekap administrasi"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/reports/administrations [get]
func (ctl *ReportController) RecapAdministration(c *gin.Context) {
	var filter dto.ReportFilter
	if err := helper.BindQuery(c, &filter); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.RecapAdministration(c.Request.Context(), filter)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil rekap administrasi", data))
}

// RecapSupervision godoc
// @Summary Rekap supervisi
// @Description Mengambil rekap hasil supervisi guru. Akses: admin.
// @Tags Reports
// @Security BearerAuth
// @Produce json
// @Param academic_year_id query string false "Filter tahun ajaran"
// @Param classroom_id query string false "Filter kelas"
// @Param teacher_id query string false "Filter guru"
// @Success 200 {object} dto.Response{data=[]dto.SupervisionRecapItem} "Berhasil mengambil rekap supervisi"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/reports/supervisions [get]
func (ctl *ReportController) RecapSupervision(c *gin.Context) {
	var filter dto.ReportFilter
	if err := helper.BindQuery(c, &filter); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.RecapSupervision(c.Request.Context(), filter)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil rekap supervisi", data))
}

// ExportAdministrationExcel godoc
// @Summary Export rekap administrasi (Excel)
// @Description Mengunduh rekap administrasi dalam format Excel (.xlsx). Akses: admin.
// @Tags Reports
// @Security BearerAuth
// @Produce octet-stream
// @Param academic_year_id query string false "Filter tahun ajaran"
// @Param classroom_id query string false "Filter kelas"
// @Param teacher_id query string false "Filter guru"
// @Success 200 {file} file "File Excel"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/reports/administrations/excel [get]
func (ctl *ReportController) ExportAdministrationExcel(c *gin.Context) {
	var filter dto.ReportFilter
	if err := helper.BindQuery(c, &filter); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	file, err := ctl.service.ExportAdministrationExcel(c.Request.Context(), filter)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.Header("Content-Disposition", "attachment; filename=rekap-administrasi.xlsx")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", file)
}

// ExportSupervisionExcel godoc
// @Summary Export rekap supervisi (Excel)
// @Description Mengunduh rekap supervisi dalam format Excel (.xlsx). Akses: admin.
// @Tags Reports
// @Security BearerAuth
// @Produce octet-stream
// @Param academic_year_id query string false "Filter tahun ajaran"
// @Param classroom_id query string false "Filter kelas"
// @Param teacher_id query string false "Filter guru"
// @Success 200 {file} file "File Excel"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/reports/supervisions/excel [get]
func (ctl *ReportController) ExportSupervisionExcel(c *gin.Context) {
	var filter dto.ReportFilter
	if err := helper.BindQuery(c, &filter); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	file, err := ctl.service.ExportSupervisionExcel(c.Request.Context(), filter)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.Header("Content-Disposition", "attachment; filename=rekap-supervisi.xlsx")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", file)
}

// ExportSupervisionPDF godoc
// @Summary Export instrumen supervisi (PDF)
// @Description Mengunduh instrumen supervisi dalam format PDF. Akses: admin.
// @Tags Reports
// @Security BearerAuth
// @Produce octet-stream
// @Param academic_year_id query string false "Filter tahun ajaran"
// @Param classroom_id query string false "Filter kelas"
// @Param teacher_id query string false "Filter guru"
// @Success 200 {file} file "File PDF"
// @Failure 400 {object} dto.Response "Query tidak valid"
// @Failure 401 {object} dto.Response "Token tidak valid"
// @Failure 403 {object} dto.Response "Bukan admin"
// @Router /api/reports/supervisions/pdf [get]
func (ctl *ReportController) ExportSupervisionPDF(c *gin.Context) {
	var filter dto.ReportFilter
	if err := helper.BindQuery(c, &filter); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	file, err := ctl.service.ExportSupervisionPDF(c.Request.Context(), filter)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.Header("Content-Disposition", "attachment; filename=instrumen-supervisi.pdf")
	c.Data(http.StatusOK, "application/pdf", file)
}
