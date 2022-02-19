package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type IHanlder = gin.HandlerFunc
type router struct {
	id      string
	method  string
	path    string
	handler IHanlder
}

type routersArray []*router

func newRouter(method string, path string, handler IHanlder) *router {
	r := router{id: uuid.New().String()}
	r.setMethod(method).setPath(path).setHandler(handler)

	if r.path == "" {
		r.setPath(fmt.Sprintf("/%s", r.id))
	}

	if r.method == "" {
		r.setMethod(http.MethodGet)
	}

	return &r
}

func (r *router) setMethod(method string) *router {
	r.method = method
	return r
}

func (r *router) setPath(path string) *router {
	r.path = path
	return r
}

func (r *router) setHandler(handler gin.HandlerFunc) *router {
	r.handler = handler
	return r
}

func NewGetRouter(path string, handler IHanlder) *router {
	return newRouter(http.MethodGet, path, handler)
}

func NewPutRouter(path string, handler IHanlder) *router {
	return newRouter(http.MethodPut, path, handler)
}

func NewPostRouter(path string, handler IHanlder) *router {
	return newRouter(http.MethodPost, path, handler)
}

func NewDeleteRouter(path string, handler IHanlder) *router {
	return newRouter(http.MethodDelete, path, handler)
}
