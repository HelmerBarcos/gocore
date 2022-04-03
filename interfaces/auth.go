package interfaces

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/request"
)

type IAuthController interface {
	HasAuthRepository() bool
	GetAuthRepository() IAuthRepository

	HasAuthService() bool
	GetAuthService() IAuthService

	HasAuthMessagingService() bool
	GetAuthMessagingService() IAuthMessagingService

	SetTokenPath(tokenPath string)
	GetTokenPath() string

	SetVerifyAccountPath(verifyAccountPath string)
	GetVerifyAccountPath() string

	SetResetPasswordPath(resetPasswordPath string)
	GetResetPasswordPath() string

	IAbstractAuthController
}

type IAbstractAuthController interface {
	SetRegistrationPath(registrationPath string)
	GetRegistrationPath() string
	SetValidationTokenPath(validationPath string)
	GetValidationTokenPath() string
	SetApiRoot(apiRoot string)
	GetApiRoot() string
}

type IAuthRepository interface {
	GetAuthController() IAuthController
	SetAuthController(controller IAuthController)

	FindUser(email string) (*models.User, errors.Error)
	UpdateUser(email string, data UpdateData) (*models.User, errors.Error)
	VerifyUser(email string) (bool, errors.Error)
	AddUser(user *models.User) (string, errors.Error)
	DeleteUser(email string) (bool, errors.Error)
	IAbstractRepository
}

type IAuthService interface {
	GetAuthController() IAuthController
	SetAuthController(controller IAuthController)

	RegisterUserByEmail(payload request.AuthRegisterPayload) (*models.User, errors.Error)
	VerifyUserEmail(payload request.AuthVerficationPayload) errors.Error

	AuthenticateUser(email string, password string) (*request.AuthToken, errors.Error)
	RefreshAccessToken(refreshToken string) (*request.AuthToken, errors.Error)

	// TODO -> the user can reset a pwd by clicking a btn. He/she recive an email with a comfirmation link
	// on that link he could create another password
	SendResetPasswordEmail(email string) errors.Error                 // -> send email for restet
	ResetPassword(payload request.AuthResetPasswordJSON) errors.Error // verify token and so change pwd

	ValidateToken(ctx *gin.Context) // verify token and so change pwd

	IAbstractService
}

type IAuthMessagingService interface {
	GetAuthController() IAuthController
	SetAuthController(controller IAuthController)

	SendVerifyEmail(payload request.AuthRegisterMessagingPayload) (bool, errors.Error)
	SendResetPasswordEmail(payload request.AuthResetPasswordEmailMessagingPayload) (bool, errors.Error)

	IAbstractMessagingService
}
