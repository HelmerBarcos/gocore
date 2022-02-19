package main

import "gitlab.com/barcos.co/go-foundations/http"

//"fmt"

//"gitlab.com/barcos.co/go-foundations/auth"

type HolaHandler struct {
	name string
}

func (h HolaHandler) GetFunc() string {
	return "im the func"
}

func main() {
	//myAuthService := auth.NewAuthService()
	//fmt.Printf("\nname of the service : %s\n\n", myAuthService.GetName())

	customHandler := HolaHandler{}

	server := http.NewServer().SetPort(8090)
	router := http.NewGetRouter("/hola", customHandler)

	server.AddRouter(router)
	server.Start()
}
