package auth

import "gitlab.com/barcos.co/go-foundations/models"

type AuthService struct {
	models.Service
}

func NewAuthService() *AuthService {
	s := AuthService{}
	s.SetName("Auth Service")
	return &s
}
