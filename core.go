package core

import (
	"gitlab.com/barcos.co/gocore/auth"
	"gitlab.com/barcos.co/gocore/http"
	"gitlab.com/barcos.co/gocore/interfaces"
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

func NewAuthService() *auth.AuthService {
	return auth.NewAuthService()
}
