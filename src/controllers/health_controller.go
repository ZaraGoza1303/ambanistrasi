package controllers

import (
	"net/http"
	"time"

	"ambanistrasi/src/dto"

	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

// Check godoc
// @Summary Health check
// @Description Mengecek apakah server berjalan. Endpoint ini di luar prefix /api.
// @Tags Health
// @Produce json
// @Success 200 {object} dto.Response "Server berjalan"
// @Router /health [get]
func (ctl *HealthController) Check(c *gin.Context) {
	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Server berjalan", gin.H{
		"status": "ok",
		"time":   time.Now(),
	}))
}
