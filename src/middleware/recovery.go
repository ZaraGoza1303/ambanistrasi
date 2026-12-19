package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"ambanistrasi/src/dto"

	"github.com/gin-gonic/gin"
)

// Recovery mengubah panic menjadi response 500.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("[PANIC] %s %s: %v\n%s", c.Request.Method, c.Request.URL.Path, recovered, debug.Stack())
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.SendErrorResponse("Terjadi kesalahan pada server", nil))
	})
}
