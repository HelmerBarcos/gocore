package main

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/base"
)

type MailjetClient struct {
	Name string
}

func NewMailjetClient() *MailjetClient {
	return &MailjetClient{Name: "MailjetClient"}
}

func (client *MailjetClient) SendEmail(email string) (bool, errors.Error) {
	return false, errors.NewError()
}

func (client *MailjetClient) SendSMS(number string) (bool, errors.Error) {
	return false, errors.NewError()
}

func (client *MailjetClient) SendIOSPushNotification(deviceId string) (bool, errors.Error) {
	return false, errors.NewError()
}

func (client *MailjetClient) SendVerifyEmail(data interfaces.RegistrationData) (bool, errors.Error) {
	return false, errors.NewError()
}

func (client *MailjetClient) SendResetPasswordEmail(email string) (bool, errors.Error) {
	return false, errors.NewError()
}

// type MongoDbClient struct {
// 	Name string
// }

// func NewMongoDbClient() *MongoDbClient {
// 	return &MongoDbClient{Name: "MongoDbClient"}
// }

type MyRepository struct {
}

func NewMyRepository() MyRepository {
	return MyRepository{}
}

func (r MyRepository) FindUser(email string) *models.User {
	return &models.User{}
}
func (r MyRepository) UpdateUser(email string, data interfaces.UpdateData) *models.User {
	return &models.User{}
}
func (r MyRepository) VerifyUser(email string) bool {
	return false
}
func (r MyRepository) AddUser(user models.User) string {
	return "AddUser"
}
func (r MyRepository) DeleteUser(email string) bool {
	return false
}

func (r MyRepository) Connect() bool {
	return false
}
func (r MyRepository) FindDocument(Id string) *base.Document {
	return &base.Document{}
}
func (r MyRepository) UpdateDocument(Id string, data interfaces.UpdateData) *models.User {
	return &models.User{}
}
func (r MyRepository) AddDocument(document base.Document) string {
	return "AddDocument"
}
func (r MyRepository) DeleteDocument(Id string) bool {
	return false
}

func main() {

	// gocore.LoadSystemConfigs()

	// server := gocore.NewServer()

	// authRepo := NewMyRepository()
	// messagingService := NewMailjetClient()
	// authService := gocore.NewAuthService(messagingService)

	// authController := gocore.NewAuthController(authService, authRepo)

	// signIn := gocore.NewGetRouter("/auth/sign-in", authController.SignIn).SetAPIKeyRequired()
	// signUp := gocore.NewPostRouter("/auth/sign-up", authController.SignUp).SetAPIKeyRequired()
	// pwdReset := gocore.NewGetRouter("/auth/password-reset", authController.PasswordReset).SetAPIKeyRequired()

	// server.AddRouter(signIn)
	// server.AddRouter(signUp)
	// server.AddRouter(pwdReset)

	// if gocore.GetSystemConfigs().IsDebugMode() {
	// 	// http://localhost:8090/api/v1/auth/send-email?email=helmerluis@hotmail.com
	// 	test := gocore.NewGetRouter("/auth/send-email", authController.SendEmailTest).SetAPIKeyRequired()
	// 	server.AddRouter(test)
	// }

	// server.SetSystemConfig(*gocore.GetSystemConfigs()).
	// 	SetPort(8090).
	// 	Start()
}
