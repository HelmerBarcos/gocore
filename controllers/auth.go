package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/factory"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/models/json"
	"golang.org/x/text/language"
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

func (controller *AuthController) Register(ctx *gin.Context) {
	var someErr *errors.Error
	var jsonReq json.AuthRegisterPayload

	if err := ctx.ShouldBindJSON(&jsonReq); err != nil {
		err := errors.NewBindingTypeError(err)
		ctx.JSON(err.HttpErrorCode, err.JSON())
		return
	}

	// currentLocale := language.English
	// lans, _, err := language.ParseAcceptLanguage(ctx.GetHeader(constants.AcceptLanguageHeader))
	// if err == nil || len(lans) > 0 {
	// 	currentLocale = lans[0]
	// }
	user, someErr := controller.authService.RegisterUserByEmail(jsonReq)
	if !someErr.IsNilError() {
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	// if !gocore.GetSystemConfigs().IsDebugMode() {
	// 	result.DeleteVerifyToken()
	// 	ctx.JSON(http.StatusCreated, result)
	// 	return
	// }
	ctx.JSON(http.StatusCreated, factory.NewRegisterResponse(user))
}

func (controller *AuthController) VerifyAccount(ctx *gin.Context) {
	verificationToken := ctx.Query("verification_token")
	ctx.JSON(http.StatusOK, gin.H{"verification_token": verificationToken})
}

func (controller *AuthController) Login(ctx *gin.Context) {

	var err *errors.Error
	email, password, ok := ctx.Request.BasicAuth()
	err.SetUnauthorized()

	if !ok || email == "" || password == "" {
		ctx.JSON(err.HttpErrorCode, err.JSON())
		return
	}

	jsonRes, err := controller.authService.AuthenticateUser(email, password)
	if !err.IsNilError() {
		ctx.JSON(err.HttpErrorCode, err.JSON())
		return
	}

	// TODO -> ensure httpOnly and secured cookie
	// c.SetCookie(TokenCookieName, jwtToken, TokenCookieMaxAge, "/", "", false, false)
	ctx.JSON(http.StatusOK, jsonRes)

}

func (controller *AuthController) PasswordReset(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 3})
}

func (controller *AuthController) SendEmailTest(ctx *gin.Context) {
	email := ctx.Query("email")
	if email != "" {

		if controller.authService.HasMessagingService() {
			data := json.AuthRegisterMessagingPayload{
				FirstName:        "Helmer",
				LastName:         "Barcos",
				Email:            email,
				Locale:           language.English,
				VerificationLink: "https://barcos.co",
				Gender:           constants.Male,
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

		ctx.JSON(http.StatusOK, gin.H{"user": user})

	} else {
		ctx.JSON(http.StatusOK, gin.H{
			"result": "no auth repository provided",
		})
	}

}
