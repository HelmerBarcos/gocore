package models

type Service struct {
	name string
}

func (s *Service) SetName(name string) *Service {
	s.name = name
	return s
}

func (s *Service) GetName() string {
	return s.name
}
