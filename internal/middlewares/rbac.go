package middlewares

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

func AuthorizeRoles(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role := ctx.GetString("userRole")
		if slices.Contains(allowedRoles, role) {
			ctx.Next()
			return
		}
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "⚠️ Forbidden : insufficient permissions"})
	}
}
