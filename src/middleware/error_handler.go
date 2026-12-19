package middleware

import (
	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"

	"github.com/gin-gonic/gin"
)

// ErrorHandler mengirim error dari c.Error(err) yang belum direspons handler.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		appErr := helper.ToAppError(c.Errors.Last().Err)
		c.JSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
	}
}
