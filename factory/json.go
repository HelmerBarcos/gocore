package factory

import (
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
