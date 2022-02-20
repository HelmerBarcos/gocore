package interfaces

import "gitlab.com/barcos.co/gocore/errors"

type IAbstractMessagingService interface {
	SendEmail(email string) (bool, errors.HttpError)
	SendSMS(number string) (bool, errors.HttpError)
	SendIOSPushNotification(deviceId string) (bool, errors.HttpError)
}
