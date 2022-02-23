package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/factory"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/json"
)

type AuthController struct {
	authRepository       interfaces.IAuthRepository
	authService          interfaces.IAuthService
	authMessagingService interfaces.IAuthMessagingService

	apiRoot           string
	loginPath         string
	registrationPath  string
	verifyAccountPath string
}

func NewAuthController(
	authRepository interfaces.IAuthRepository,
	authService interfaces.IAuthService,
	authMessagingService interfaces.IAuthMessagingService) *AuthController {

	controller := AuthController{
		authRepository:       authRepository,
		authService:          authService,
		authMessagingService: authMessagingService,
	}

	authRepository.SetAuthController(&controller)
	authService.SetAuthController(&controller)
	authMessagingService.SetAuthController(&controller)

	return &controller
}

func (controller *AuthController) HasAuthRepository() bool {
	return controller.authRepository != nil
}

func (controller *AuthController) GetAuthRepository() interfaces.IAuthRepository {
	return controller.authRepository
}

func (controller *AuthController) HasAuthService() bool {
	return controller.authService != nil
}

func (controller *AuthController) GetAuthService() interfaces.IAuthService {
	return controller.authService
}

func (controller *AuthController) HasAuthMessagingService() bool {
	return controller.authMessagingService != nil
}
func (controller *AuthController) GetAuthMessagingService() interfaces.IAuthMessagingService {
	return controller.authMessagingService
}

func (controller *AuthController) SetLoginPath(loginPath string) {
	controller.loginPath = loginPath
}

func (controller *AuthController) GetLoginPath() string {
	return controller.loginPath
}

func (controller *AuthController) SetRegistrationPath(registrationPath string) {
	controller.registrationPath = registrationPath
}

func (controller *AuthController) GetRegistrationPath() string {
	return controller.registrationPath
}

func (controller *AuthController) SetVerifyAccountPath(verifyAccountPath string) {
	controller.verifyAccountPath = verifyAccountPath
}

func (controller *AuthController) GetVerifyAccountPath() string {
	return controller.verifyAccountPath
}

func (controller *AuthController) SetApiRoot(apiRoot string) {
	controller.apiRoot = apiRoot
}

func (controller *AuthController) GetApiRoot() string {
	return controller.apiRoot
}

func (controller *AuthController) Login(ctx *gin.Context) {

	var someErr errors.Error
	var jsonRes *json.AuthToken
	email, password, ok := ctx.Request.BasicAuth()
	someErr.SetUnauthorized()

	if !ok || email == "" || password == "" {
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	jsonRes, someErr = controller.GetAuthService().AuthenticateUser(email, password)
	if !someErr.IsNilError() {
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	// TODO -> ensure httpOnly and secured cookie
	// c.SetCookie(TokenCookieName, jwtToken, TokenCookieMaxAge, "/", "", false, false)
	ctx.JSON(http.StatusOK, jsonRes)

}

func (controller *AuthController) Register(ctx *gin.Context) {
	var someErr errors.Error
	var user *models.User
	var jsonReq json.AuthRegisterPayload

	if err := ctx.ShouldBindJSON(&jsonReq); err != nil {
		someErr = errors.NewBindingTypeError(err)
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	// currentLocale := language.English
	// lans, _, err := language.ParseAcceptLanguage(ctx.GetHeader(constants.AcceptLanguageHeader))
	// if err == nil || len(lans) > 0 {
	// 	currentLocale = lans[0]
	// }
	user, someErr = controller.GetAuthService().RegisterUserByEmail(jsonReq)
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
	var someErr errors.Error
	var queryReq json.AuthVerficationPayload

	if err := ctx.ShouldBindQuery(&queryReq); err != nil {
		someErr = errors.NewBindingTypeError(err)
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	someErr = controller.GetAuthService().VerifyUserEmail(queryReq)
	if !someErr.IsNilError() {
		ctx.JSON(someErr.HttpErrorCode, someErr.JSON())
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (controller *AuthController) PasswordReset(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"path": ctx.FullPath(), "number": 3})
}
