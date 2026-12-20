package middleware

import (
	"ambanistrasi/src/helper"

	"github.com/gin-gonic/gin"
)

// RequireRoles membatasi handler hanya untuk role yang disebutkan.
func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *gin.Context) {
		role := c.GetString(helper.ContextRoleKey)
		if _, ok := allowed[role]; !ok {
			abortWithError(c, helper.Forbidden("Anda tidak memiliki akses untuk aksi ini"))
			return
		}

		c.Next()
	}
}
