package interfaces

import "gitlab.com/barcos.co/gocore/models"

type UpdateData = map[string]interface{}

type IAbstractRepository interface {
	Connect() bool
	FindDocument(Id string) *models.BaseModel
	UpdateDocument(Id string, data UpdateData) *models.User
	AddDocument(document models.BaseModel) string
	DeleteDocument(Id string) bool
}
