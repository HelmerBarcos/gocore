package main

import (
	"fmt"

	"gitlab.com/barcos.co/go-foundations/auth"
)

func main() {
	myAuthService := auth.NewAuthService()
	fmt.Printf("name of the service : %s", myAuthService.GetName())
}
