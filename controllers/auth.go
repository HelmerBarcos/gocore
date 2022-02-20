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

func (controller *AuthController) HasRepository() bool {
	return controller.authrepository != nil
}

func (controller *AuthController) GetRepository() interfaces.IAuthRepository {
	return controller.authrepository
}

func NewAuthController(service interfaces.IAuthService, repository interfaces.IAuthRepository) *AuthController {
	return &AuthController{authService: service, authrepository: repository}
}

func (controller *AuthController) SignIn(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 1})
}

func (controller *AuthController) SignUp(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 2})
}

func (controller *AuthController) PasswordReset(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 3})
}

func (controller *AuthController) SendEmailTest(ctx *gin.Context) {
	email := ctx.Query("email")
	if email != "" {

		if controller.authService.HasMessagingService() {
			data := interfaces.RegistrationData{
				Name:             "Test User",
				Email:            email,
				VerificationLink: "https://barcos.co",
			}
			ok, err := controller.authService.GetMessagingService().SendVerifyEmail(data)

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

func (controller *AuthController) Test(ctx *gin.Context) {
	id := ctx.Query("id")

	if controller.HasRepository() {
		user, err := controller.GetRepository().FindUser(id)
		if !err.IsNilError() {
			ctx.JSON(err.HttpErrorCode, err.JSON())
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"frist_name": user.FirstName,
			"last_name":  user.LastName,
			"email":      user.Email,
			"id":         user.Id,
		})

	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"result": "no auth repository provided",
		})
	}

}
