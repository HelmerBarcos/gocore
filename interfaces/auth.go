package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
)

type RegistrationData struct {
	Name             string
	Email            string
	VerificationLink string
}

type IAuthRepository interface {
	FindUser(email string) (*models.User, *errors.Error)
	UpdateUser(email string, data UpdateData) (*models.User, *errors.Error)
	VerifyUser(email string) (bool, *errors.Error)
	AddUser(user models.User) (string, *errors.Error)
	DeleteUser(email string) (bool, *errors.Error)
	IAbstractRepository
}

type IAuthService interface {
	GetMessagingService() IAuthMessagingService
	HasMessagingService() bool
	IAbstractService
}

type IAuthMessagingService interface {
	SendVerifyEmail(data RegistrationData) (bool, errors.Error)
	SendResetPasswordEmail(email string) (bool, errors.Error)
	IAbstractMessagingService
}
