package main

import (
	core "gitlab.com/barcos.co/gocore"
	"gitlab.com/barcos.co/gocore/errors"
)

type MailjetClient struct {
	Name string
}

func NewMailjetClient() *MailjetClient {
	return &MailjetClient{Name: "MailjetClient"}
}

func (client *MailjetClient) SendEmail(email string) (bool, errors.HttpError) {
	return false, errors.NewHttpError()
}

func (client *MailjetClient) SendSMS(number string) (bool, errors.HttpError) {
	return false, errors.NewHttpError()
}

func (client *MailjetClient) SendIOSPushNotification(deviceId string) (bool, errors.HttpError) {
	return false, errors.NewHttpError()
}

func (client *MailjetClient) SendVerifyEmailAddressEmail(email string) (bool, errors.HttpError) {
	return false, errors.NewHttpError()
}

func (client *MailjetClient) SendResetPasswordEmail(email string) (bool, errors.HttpError) {
	return false, errors.NewHttpError()
}

func main() {

	core.LoadSystemConfigs()

	server := core.NewServer()
	auth := core.NewAuthService()
	auth.SetMessagingService(NewMailjetClient())

	signIn := core.NewGetRouter("/auth/sign-in", auth.SignIn).SetAPIKeyRequired()
	signUp := core.NewPostRouter("/auth/sign-up", auth.SignIn).SetAPIKeyRequired()
	pwdReset := core.NewGetRouter("/auth/password-reset", auth.SignIn).SetAPIKeyRequired()

	server.AddRouter(signIn)
	server.AddRouter(signUp)
	server.AddRouter(pwdReset)

	server.SetSystemConfig(*core.GetSystemConfigs()).
		SetPort(8090).
		Start()
}
