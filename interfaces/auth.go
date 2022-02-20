package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
)

type IAuthRepository interface {
	FindUser(email string) *models.User
	UpdateUser(email string, data UpdateData) *models.User
	VerifyUser(email string) bool
	AddUser(user models.User) string
	DeleteUser(email string) bool
	IAbstractRepository
}

type IAuthService interface {
	GetMessagingService() IAuthMessagingService
	HasMessagingService() bool
	IAbstractService
}

type IAuthMessagingService interface {
	SendVerifyEmailAddressEmail(email string) (bool, errors.HttpError)
	SendResetPasswordEmail(email string) (bool, errors.HttpError)
	IAbstractMessagingService
}
