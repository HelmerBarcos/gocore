package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/json"
)

type IAuthRepository interface {
	FindUser(email string) (*models.User, *errors.Error)
	UpdateUser(email string, data UpdateData) (*models.User, *errors.Error)
	VerifyUser(email string) (bool, *errors.Error)
	AddUser(user models.User) (string, *errors.Error)
	DeleteUser(email string) (bool, *errors.Error)
	IAbstractRepository
}

type IAuthService interface {
	RegisterUserByEmail(payload json.AuthRegisterPayload) (*models.User, *errors.Error)
	VerifyUserEmail(payload json.AuthVerficationPayload) *errors.Error

	AuthenticateUser(email string, password string) (*json.AuthToken, *errors.Error)

	// TODO -> the user can reset a pwd by clicking a btn. He/she recive an email with a comfirmation link
	// on that link he could create another password
	ResetUserPassword(email string) *errors.Error                                // -> send email for restet
	ChangeUserPassword(payload json.AuthChangeUserPasswordPayload) *errors.Error // verify token and so change pwd

	GetAuthRepository() *IAuthRepository
	HasAuthRepository() bool

	GetMessagingService() IAuthMessagingService
	HasMessagingService() bool
	IAbstractService
}

type IAuthMessagingService interface {
	SendVerifyEmail(payload json.AuthRegisterMessagingPayload) (bool, errors.Error)
	SendResetPasswordEmail(email string) (bool, errors.Error)
	IAbstractMessagingService
}
