package routes

import (
	"ambanistrasi/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterProfile(rg *gin.RouterGroup, ctl *controllers.UserController) {
	g := rg.Group("/profile")
	g.GET("", ctl.GetProfile)
	g.PATCH("", ctl.UpdateProfile)
	g.DELETE("/avatar", ctl.DeleteAvatar)
	g.PATCH("/password", ctl.ChangePassword)
}
