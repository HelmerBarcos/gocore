package core

import (
	"gitlab.com/barcos.co/gocore/controllers"
	"gitlab.com/barcos.co/gocore/http"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/services"
	"gitlab.com/barcos.co/gocore/system"
)

func LoadSystemConfigs() {
	GetSystemConfigs()
}

func GetSystemConfigs() *system.SystemConfig {
	return system.GetSystemConfigs()
}

func NewServer() *http.Server {
	return http.NewServer()
}

func NewGetRouter(path string, handlers ...interfaces.IHanlder) *http.Router {
	return http.NewGetRouter(path, handlers...)
}

func NewPutRouter(path string, handlers ...interfaces.IHanlder) *http.Router {
	return http.NewPutRouter(path, handlers...)
}

func NewPostRouter(path string, handlers ...interfaces.IHanlder) *http.Router {
	return http.NewPostRouter(path, handlers...)
}

func NewDeleteRouter(path string, handlers ...interfaces.IHanlder) *http.Router {
	return http.NewDeleteRouter(path, handlers...)
}

func NewAuthController(service interfaces.IAuthService, repository interfaces.IAuthRepository) *controllers.AuthController {
	return controllers.NewAuthController(service, repository)
}

func NewAuthService(messagingService interfaces.IAuthMessagingService) *services.AuthService {
	return services.NewAuthService(messagingService interfaces.IAuthMessagingService)
}

// func NewAuthRepository() *repositories.AuthRepository {
// 	return repositories.NewAuthRepository()
// }
