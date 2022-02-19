package interfaces

import "gitlab.com/barcos.co/gocore/models"

type UpdateData = map[string]interface{}

type IDBClient interface {
	FindUser(email string) *models.User
	UpdateUser(email string, data UpdateData) *models.User
	VerifyUser(email string) bool
	AddUser(user models.User) string
	DeleteUser(email string) bool
}
