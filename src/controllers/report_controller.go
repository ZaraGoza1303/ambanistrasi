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
