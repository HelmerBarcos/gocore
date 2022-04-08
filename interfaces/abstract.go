package interfaces

import (
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/base"
)

type INamedInstance interface {
	GetName() string
	SetName(name string)
}

type IAbstractController interface {
	SetApiRoot(apiRoot string)
	GetApiRoot() string
	INamedInstance
}

type IAbstractService interface {
	INamedInstance
}

type UpdateData = map[string]interface{}
type IAbstractRepository interface {
	Connect() (bool, errors.Error)
	FindDocument(Id string) (*base.Document, errors.Error)
	UpdateDocument(Id string, data UpdateData) (*models.User, errors.Error)
	AddDocument(document base.Document) (string, errors.Error)
	DeleteDocument(Id string) (bool, errors.Error)
	INamedInstance
}
