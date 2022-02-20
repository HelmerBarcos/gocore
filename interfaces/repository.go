package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
)

type UpdateData = map[string]interface{}

type IAbstractRepository interface {
	Connect() (bool, *errors.Error)
	FindDocument(Id string) (*models.BaseModel, *errors.Error)
	UpdateDocument(Id string, data UpdateData) (*models.User, *errors.Error)
	AddDocument(document models.BaseModel) (string, *errors.Error)
	DeleteDocument(Id string) (bool, *errors.Error)
}
