package http

import (
	"net/http"

	uuid "github.com/satori/go.uuid"
)

type router struct {
	id     string
	method string
}

type routersArray []*router

func newRouter() *router {
	return &router{id: uuid.NewV4().String()}
}

func (r *router) setMethod(method string) *router {
	r.method = method
	return r
}

func NewGetRouter() *router {
	return newRouter().setMethod(http.MethodGet)
}

func NewPutRouter() *router {
	return newRouter().setMethod(http.MethodPut)
}

func NewPostRouter() *router {
	return newRouter().setMethod(http.MethodPost)
}

func NewDeleteRouter() *router {
	return newRouter().setMethod(http.MethodDelete)
}
