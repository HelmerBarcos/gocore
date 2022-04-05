package interfaces

import "gitlab.com/barcos.co/gocore/errors"

type IMessagingServiceTemplate interface {
	GetTemplateID() string
	GetSubject(subject string)
	GetSender(email string, name string)
	GetReciver(email string, name string)
	GetVariables(variables map[string]interface{})
}

type IAbstractMessagingService interface {
	SendEmail(email string) (bool, errors.Error)
	SendSMS(number string) (bool, errors.Error)
	SendIOSPushNotification(deviceId string) (bool, errors.Error)
	SendEmailWithTemplate(template IMessagingServiceTemplate) (bool, errors.Error)
}
