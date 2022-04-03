package interfaces

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/errors"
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

	SetLoginPath(loginPath string)
	GetLoginPath() string

	IAbstractAuthController

	// SetVerifyOTP(verifyOTPPath string)
	// GetVerifyOTPPath() string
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
	// VerifyOTPToken(payload request.OTPAuthPayload) (*models.User, *helpers.JWTClaims, errors.Error)

	ValidateToken(ctx *gin.Context) // verify token and so change pwd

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
