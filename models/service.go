package models

type AstractService struct {
	name string
}

func (s *AstractService) SetName(name string) {
	s.name = name
}

func (s *AstractService) GetName() string {
	return s.name
}
