package middleware

import (
	"strings"

	"ambanistrasi/src/dto"
	"ambanistrasi/src/helper"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	jwt *helper.JWTManager
}

func NewAuthMiddleware(jwtManager *helper.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{jwt: jwtManager}
}

// abortWithError mengirim response error lalu menghentikan handler.
func abortWithError(c *gin.Context, err error) {
	appErr := helper.ToAppError(err)
	c.AbortWithStatusJSON(appErr.Code, dto.SendErrorResponse(appErr.Message, appErr.Errors))
}

// Authenticate memvalidasi Bearer token.
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if header == "" {
			abortWithError(c, helper.Unauthorized("Token autentikasi tidak ditemukan"))
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			abortWithError(c, helper.Unauthorized("Format token tidak valid"))
			return
		}

		claims, err := m.jwt.ParseAccessToken(strings.TrimSpace(parts[1]))
		if err != nil {
			abortWithError(c, err)
			return
		}

		helper.SetAuthContext(c, claims)
		c.Next()
	}
}
