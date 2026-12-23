package controllers

import (
	"net/http"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"
	"ambanistrasi/src/services"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	service services.AuthService
}

func NewAuthController(service services.AuthService) *AuthController {
	return &AuthController{service: service}
}

// Login godoc
// @Summary Login
// @Description Autentikasi dengan email dan password. Mengembalikan data user, access token, dan refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Kredensial login"
// @Success 200 {object} dto.Response{data=dto.LoginResponse} "Login berhasil"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Email atau password salah"
// @Router /api/auth/login [post]
func (ctl *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	res, err := ctl.service.Login(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Login berhasil", res))
}

// Refresh godoc
// @Summary Perbarui access token
// @Description Menukar refresh token yang valid dengan pasangan access token dan refresh token baru.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} dto.Response{data=dto.TokenResponse} "Token berhasil diperbarui"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Refresh token tidak valid atau kedaluwarsa"
// @Router /api/auth/refresh [post]
func (ctl *AuthController) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	res, err := ctl.service.Refresh(c.Request.Context(), req)
	if err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Token berhasil diperbarui", res))
}

// Logout godoc
// @Summary Logout
// @Description Mencabut refresh token sehingga tidak bisa dipakai lagi.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} dto.Response "Logout berhasil"
// @Failure 400 {object} dto.Response "Validasi request gagal"
// @Failure 401 {object} dto.Response "Refresh token tidak valid"
// @Router /api/auth/logout [post]
func (ctl *AuthController) Logout(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := helper.BindJSON(c, &req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	if err := ctl.service.Logout(c.Request.Context(), req); err != nil {
		appErr := helper.ToAppError(err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
		return
	}

	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Logout berhasil", nil))
}
