package interfaces

import "gitlab.com/barcos.co/gocore/errors"

type IAbstractMessagingService interface {
	SendEmail(email string) (bool, errors.Error)
	SendSMS(number string) (bool, errors.Error)
	SendIOSPushNotification(deviceId string) (bool, errors.Error)
}
