package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *AuthService) ResetPassword(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "has_messaging_service": s.HasMessagingService()})
}
