package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/helpers"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/request"
)

type IOTPAuthController interface {
	HasOTPAuthRepository() bool
	GetOTPAuthRepository() IOTPAuthRepository

	HasOTPAuthService() bool
	GetOTPAuthService() IOTPAuthService

	HasOTPAuthMessagingService() bool
	GetOTPAuthMessagingService() IOTPAuthMessagingService

	SetApiRoot(apiRoot string)
	GetApiRoot() string

	SetRegistrationPath(registrationPath string)
	GetRegistrationPath() string

	SetLoginPath(loginPath string)
	GetLoginPath() string

	SetVerifyOTP(verifyOTPPath string)
	GetVerifyOTPPath() string
}

type IOTPAuthRepository interface {
	GetOTPAuthController() IOTPAuthController
	SetOTPAuthController(controller IOTPAuthController)

	FindUser(email string) (*models.User, errors.Error)
	UpdateUser(email string, data UpdateData) (*models.User, errors.Error)
	VerifyUser(email string) (bool, errors.Error)
	AddUser(user *models.User) (string, errors.Error)
	DeleteUser(email string) (bool, errors.Error)
	IAbstractRepository
}

type IOTPAuthService interface {
	GetOTPAuthController() IOTPAuthController
	SetOTPAuthController(controller IOTPAuthController)

	Login(email string) errors.Error
	RegisterUserByEmail(payload request.OTPAuthRegisterPayload) (*models.User, errors.Error)
	AuthenticateUser(payload request.OTPAuthPayload) (*request.AuthToken, errors.Error)
	VerifyOTPToken(payload request.OTPAuthPayload) (*models.User, *helpers.JWTClaims, errors.Error)
	IAbstractService
}

type IOTPAuthMessagingService interface {
	GetOTPAuthController() IOTPAuthController
	SetOTPAuthController(controller IOTPAuthController)

	SendOTPLoginEmail(payload request.OTPAuthLoginMessagingPayload) (bool, errors.Error)

	// SendVerifyEmail(payload request.AuthRegisterMessagingPayload) (bool, errors.Error)
	// SendResetPasswordEmail(payload request.AuthResetPasswordEmailMessagingPayload) (bool, errors.Error)

	IAbstractMessagingService
}
