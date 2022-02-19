package http

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type server struct {
	routers   routersArray
	port      int
	ginEngine *gin.Engine
}

func NewServer() *server {
	s := server{port: 8080, ginEngine: gin.Default()}
	s.routers = routersArray{}
	return &s
}

func (s *server) AddRouter(r *router) {
	s.routers = append(s.routers, r)
}

func (s *server) GetPort() int {
	return s.port
}
func (s *server) SetPort(port int) *server {
	s.port = port
	return s
}

func (s *server) Start() {
	for _, router := range s.routers {
		fmt.Printf("Adding %s router %s on path %s\n", router.method, router.id, router.path)
		switch router.method {
		case http.MethodGet:
			s.ginEngine.GET(router.path, router.handler)
		case http.MethodPut:
			s.ginEngine.PUT(router.path, router.handler)
		case http.MethodPost:
			s.ginEngine.POST(router.path, router.handler)
		case http.MethodDelete:
			s.ginEngine.DELETE(router.path, router.handler)
		default:
			fmt.Printf("Method %s not handled\n", router.method)
		}
	}

	fmt.Printf("Http server starting at port %d\n", s.port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", s.port), nil); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Http server successfully started at port %d\n", s.port)

}
