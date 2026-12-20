package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type SchoolProfileController struct {
	service services.SchoolProfileService
}

func NewSchoolProfileController(service services.SchoolProfileService) *SchoolProfileController {
	return &SchoolProfileController{service: service}
}

func (ctl *SchoolProfileController) Get(c *gin.Context) {
	data, err := ctl.service.Get(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Berhasil mengambil profil sekolah", data))
}

func (ctl *SchoolProfileController) Update(c *gin.Context) {
	var req dto.UpdateSchoolProfileRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.Update(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Profil sekolah berhasil diperbarui", data))
}

func (ctl *SchoolProfileController) UploadLogo(c *gin.Context) {
	file, err := c.FormFile("logo")
	if err != nil {
		appErr := helper.ToAppError(helper.BadRequest("File logo wajib diunggah"))
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	data, err := ctl.service.UploadLogo(c.Request.Context(), file)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Logo sekolah berhasil diperbarui", data))
}

func (ctl *SchoolProfileController) DeleteLogo(c *gin.Context) {
	data, err := ctl.service.DeleteLogo(c.Request.Context())
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Logo sekolah berhasil dihapus", data))
}
