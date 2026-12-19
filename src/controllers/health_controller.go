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

func (ctl *HealthController) Check(c *gin.Context) {
	c.JSON(http.StatusOK, dto.SendSuccessfulResponse("Server berjalan", gin.H{
		"status": "ok",
		"time":   time.Now(),
	}))
}
