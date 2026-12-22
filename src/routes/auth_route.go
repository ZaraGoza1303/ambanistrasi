package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterAuth(rg *gin.RouterGroup, ctl *controllers.AuthController) {
	g := rg.Group("/auth")
	g.POST("/login", ctl.Login)
	g.POST("/refresh", ctl.Refresh)
	g.POST("/logout", ctl.Logout)
}
