package models

import (
	"fmt"
	"time"

	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/models/base"
)

type User struct {
	Email               base.Email           `bson:"email,omitempty" json:"email"`
	FirstName           string               `bson:"first_name,omitempty" json:"first_name,omitempty"`
	LastName            string               `bson:"last_name,omitempty" json:"last_name,omitempty"`
	Password            string               `bson:"password,omitempty" json:"password,omitempty"`
	PasswordLastResetAt *time.Time           `bson:"password_reset_at,omitempty" json:"password_reset_at,omitempty"`
	State               constants.UserState  `bson:"state,omitempty" json:"state,omitempty"`
	Gender              constants.UserGender `bson:"gender,omitempty" json:"gender,omitempty"`
	DocumentNumber      string               `bson:"document_number,omitempty" json:"document_number,omitempty"`
	UserGroups          []string             `bson:"user_groups,omitempty" json:"user_groups,omitempty"`

	ID        string     `bson:"_id,omitempty" json:"_id,omitempty"`
	CreatedAt *time.Time `bson:"created_at,omitempty" json:"created_at,omitempty"`
	UpdatedAt *time.Time `bson:"updated_at,omitempty" json:"updated_at,omitempty"`
	base.IDocument

	// createdBy interface{} `bson:"created_by,omitempty" json:"created_by,omitempty"`
	// updatedBy interface{} `bson:"updated_by,omitempty" json:"updated_by,omitempty"`
}

func (user *User) GetID() string {
	return user.ID
}

func (user *User) SetID(id string) *User {
	user.ID = id
	return user
}

func (user *User) GetEmail() string {
	return user.Email.GetEmail()
}

func (user *User) IsVerified() bool {
	return user.Email.Verified
}

func (user *User) SetVerified() *User {
	now := time.Now()
	user.Email = base.Email{}
	user.Email.Verified = true
	user.Email.VerifiedAt = &now
	user.State = constants.Active
	return user
}

// func (user *User) SetUpdated(by string) *User {
// 	now := time.Now()
// 	user.UpdatedAt = &now
// 	user.UpdatedBy = by
// 	return user
// }

func (u *User) SetGender(gender constants.UserGender) error {
	switch gender {
	case constants.Male:
	case constants.Female:
	case constants.Other:
	default:
		return fmt.Errorf("%v is not a valid gender", gender)
	}
	u.Gender = gender
	return nil
}
