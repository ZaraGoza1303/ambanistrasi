package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type AdministrationController struct {
	service services.AdministrationService
}

func NewAdministrationController(service services.AdministrationService) *AdministrationController {
	return &AdministrationController{service: service}
}

func (ctl *AdministrationController) GetByAssignment(c *gin.Context) {
	assignmentID, err := helper.ParseUUIDParam(c, "assignmentId")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.GetByAssignment(c.Request.Context(), assignmentID)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil checklist administrasi", data))
}

func (ctl *AdministrationController) GetByID(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil data administrasi", data))
}

func (ctl *AdministrationController) Submit(c *gin.Context) {
	var req dto.SubmitAdministrationRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Submit(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengirim administrasi", data))
}

func (ctl *AdministrationController) Review(c *gin.Context) {
	id, err := helper.ParseUUIDParam(c, "id")
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	reviewerID, ok := helper.GetUserID(c)
	if !ok {
		appErr := helper.Unauthorized("Unauthorized")
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	var req dto.ReviewAdministrationRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Review(c.Request.Context(), id, reviewerID, req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil meninjau administrasi", data))
}

func (ctl *AdministrationController) Delete(c *gin.Context) {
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

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil menghapus administrasi", nil))
}
