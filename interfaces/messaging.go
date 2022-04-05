package interfaces

import "gitlab.com/barcos.co/gocore/errors"

type IEmailTemplate interface {
	GetTemplateID() string
	SetSubject(subject string)
	SetSender(email string, name string)
	SetReciver(email string, name string)
	SetVariables(variables map[string]interface{})
}

type IAbstractMessagingService interface {
	SendEmail(email string) (bool, errors.Error)
	SendSMS(number string) (bool, errors.Error)
	SendIOSPushNotification(deviceId string) (bool, errors.Error)
	SendEmailWithTemplate(template IEmailTemplate) (bool, errors.Error)
}
