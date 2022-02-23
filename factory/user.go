package factory

import (
	"time"

	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/helpers"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/base"
	"gitlab.com/barcos.co/gocore/models/json"
)

func NewVerifiedUser(userID string) *models.User {
	user := models.User{}
	return user.SetVerified().SetUpdated(userID).SetID(userID)
}

func NewUser(payload json.AuthRegisterPayload) (*models.User, errors.Error) {
	now := time.Now()
	hashedPassword, someErr := helpers.NewHashedPasswordFromString(payload.Password)
	if !someErr.IsNilError() {
		return nil, someErr
	}

	user := models.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Password:  hashedPassword,
		State:     constants.Pending,
	}

	user.Email = base.Email{
		Email: payload.Email,
		VerifiedDocument: base.VerifiedDocument{
			Verified: false,
		},
	}

	user.CreatedAt = &now

	return &user, someErr
}
