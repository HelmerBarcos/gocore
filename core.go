package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corehttp "gitlab.com/barcos.co/gocore/http"
)

func getHola(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "OK"})
}

func main() {
	//myAuthService := auth.NewAuthService()
	//fmt.Printf("\nname of the service : %s\n\n", myAuthService.GetName())

	server := corehttp.NewServer().SetPort(8090)
	router := corehttp.NewGetRouter("/hola", getHola)

	server.AddRouter(router)
	server.Start()
}
