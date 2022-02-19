package interfaces

type IService interface {
	GetName() string
	SetName(name string) *IService
}
