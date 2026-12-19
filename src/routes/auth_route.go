package routes

import (
	"ambanistrasi/src/controllers"
	"ambanistrasi/src/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterAuth(rg *gin.RouterGroup, ctl *controllers.AuthController, auth *middleware.AuthMiddleware) {
	g := rg.Group("/auth")
	g.POST("/login", ctl.Login)
	g.POST("/refresh", ctl.Refresh)
	g.POST("/logout", ctl.Logout)
	g.GET("/me", auth.Authenticate(), ctl.Me)
}
