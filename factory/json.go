package factory

import (
	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/helpers"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/json"
	"golang.org/x/text/language"
)

func NewRegisterResponse(user *models.User) *json.AuthRegisterResult {
	return &json.AuthRegisterResult{UserId: user.ID}
}

func NewRegisterMessagingPayload(user *models.User, verificationLink string) *json.AuthRegisterMessagingPayload {
	return &json.AuthRegisterMessagingPayload{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email.Email,
		// TODO chnage language
		Locale:           language.English,
		VerificationLink: verificationLink,
		Gender:           user.Gender,
	}
}

func NewAuthToken(accessToken string, expiresIn float64, refreshToken string) *json.AuthToken {
	return &json.AuthToken{
		AccessToken:  accessToken,
		ExpiresIn:    expiresIn,
		RefreshToken: refreshToken,
		TokenType:    constants.BearerTokenType,
	}
}

func NewJWTClaims(user *models.User, scopes ...string) helpers.JWTClaims {
	claims := helpers.JWTClaims{
		RegisteredClaims: helpers.GetRegisteredClaims(user.GetID()),
		Email:            user.GetEmail(),
		FirstName:        user.FirstName,
		LastName:         user.LastName,
	}

	claims.Scopes = append(claims.Scopes, scopes...)
	return claims
}
