package request

import (
	"gitlab.com/barcos.co/gocore/constants"
)

type OTPAuthRegisterPayload struct {
	// TODO find a locale for verification
	// Locale    language.Tag `json:"locale" binding:"??"`
	Email     string `json:"email" binding:"required,email"`
	FirstName string `json:"first_name" binding:"required,min=2,max=100"`
	LastName  string `json:"last_name" binding:"required,min=2,max=100"`
	// TODO register the custom bindig
	// Gender   constants.UserGender `json:"gender" binding:"required,gocoreGender"`
}

type OTPAuthLoginMessagingPayload struct {
	FirstName string
	LastName  string
	Email     string
	OTPLink   string
	Gender    constants.UserGender
}

type OTPAuthPayload struct {
	OPTToken string `json:"opt_token" form:"opt_token" binding:"required"`
}
