package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/base"
)

type UpdateData = map[string]interface{}

type IAbstractRepository interface {
	Connect() (bool, errors.Error)
	FindDocument(Id string) (*base.IDocument, errors.Error)
	UpdateDocument(Id string, data UpdateData) (*models.User, errors.Error)
	AddDocument(document base.IDocument) (string, errors.Error)
	DeleteDocument(Id string) (bool, errors.Error)
}
