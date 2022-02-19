package http

import "fmt"

type server struct {
	routers routersArray
}

func NewServer() *server {
	s := server{}
	s.routers = routersArray{}
	return &s
}

func (s *server) AddRouter(r *router) {
	s.routers = append(s.routers, r)
}

func (s *server) Start() {
	for _, value := range s.routers {
		fmt.Printf("Starting router %s with id %s", value.method, value.id)
	}
}
