package example

import (
	"github.com/joho/godotenv"
	"gitlab.com/barcos.co/gocore"
	ownrepositories "gitlab.com/barcos.co/gocore/example/ownrepositories"
	ownservices "gitlab.com/barcos.co/gocore/example/ownservices"
)

func main() {

	godotenv.Load()
	gocore.LoadSystemConfigs()

	server := gocore.NewServer().SetApiRoot("/api/v1")

	authRepo := ownrepositories.NewAuthRepository()
	authService := gocore.NewAuthService()
	authMessagingService := ownservices.NewMessagingClient()

	authController := gocore.NewAuthController(authRepo, authService, authMessagingService)
	authController.SetApiRoot(server.GetApiRoot())

	// /api/v1/auth/token?grant_type=password
	// Basic Auth
	// /api/v1/auth/token?grant_type=refresh_token&refresh_token=some-token.jwt
	authController.SetTokenPath("/auth/token")
	authController.SetRegistrationPath("/auth/register")
	authController.SetVerifyAccountPath("/auth/verify_account")
	authController.SetResetPasswordPath("/auth/reset_password")

	login := gocore.NewPostRouter(authController.GetTokenPath(), authController.Token)
	register := gocore.NewPostRouter(authController.GetRegistrationPath(), authController.Register)
	verifyAccount := gocore.NewGetRouter(authController.GetVerifyAccountPath(), authController.VerifyAccount)
	resetPassword := gocore.NewPostRouter(authController.GetResetPasswordPath(), authController.ResetPassword)

	server.
		AddRouter(login.SetAPIKeyRequired()).
		AddRouter(register.SetAPIKeyRequired()).
		AddRouter(verifyAccount.SetAPIKeyRequired()).
		AddRouter(resetPassword.SetAPIKeyRequired()).
		SetSystemConfig(*gocore.GetSystemConfigs()).
		Start()
}
