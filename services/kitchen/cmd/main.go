package main

import (
	kitchen "github.com/JasonnSW/microservices-testing/services/kitchen/http"
)

func main() {
	httpServer := kitchen.NewHttpServer(":1000")
	httpServer.Run()
}
