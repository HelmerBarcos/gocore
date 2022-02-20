package controllers

import (
	"fmt"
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

func (s *AuthController) SendEmailTest(ctx *gin.Context) {
	email := ctx.Query("email")
	if email != "" {

		fmt.Println("has service ", s.authService.HasMessagingService())
		if s.authService.HasMessagingService() {
			data := interfaces.RegistrationData{
				Name:             "Test User",
				Email:            "helmer@barcos.co",
				VerificationLink: "https://barcos.co",
			}
			ok, err := s.authService.GetMessagingService().SendVerifyEmail(data)

			if !err.IsNilError() {
				ctx.JSON(http.StatusOK, gin.H{
					"result": fmt.Sprintf("Verify email to %s couldnt be sent", email),
					"err":    err.JSON(),
				})
			}

			if ok {
				ctx.JSON(http.StatusOK, gin.H{
					"result": fmt.Sprintf("Verify email to %s successfully sent", email),
				})
			} else {
				ctx.JSON(http.StatusOK, gin.H{
					"result": fmt.Sprintf("Verify email to %s couldnt be sent", email),
				})
			}

		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"result": "MessagingService not provided",
			})
		}

	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"result": "no email address provided",
		})
	}

}
