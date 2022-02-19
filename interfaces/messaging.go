package interfaces

import "gitlab.com/barcos.co/gocore/errors"

type IMessagingService interface {
	SendEmail(email string) (bool, errors.HttpError)
	SendSMS(number string) (bool, errors.HttpError)
	SendIOSPushNotification(deviceId string) (bool, errors.HttpError)
}

type IAuthMessagingService interface {
	SendVerifyEmailAddressEmail(email string) (bool, errors.HttpError)
	SendResetPasswordEmail(email string) (bool, errors.HttpError)
	IMessagingService
}
