package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/interfaces"
)

type AuthController struct {
	authService    interfaces.IAuthService
	authrepository interfaces.IAuthRepository
}

func NewAuthController(service interfaces.IAuthService, repository interfaces.IAuthRepository) *AuthController {
	return &AuthController{authService: service, authrepository: repository}
}

func (s *AuthController) SignIn(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 1})
}

func (s *AuthController) SignUp(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 2})
}

func (s *AuthController) PasswordReset(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 3})
}
