package main

import "github.com/JasonnSW/microservices-testing/services/orders"

func main() {
	httpServer := orders.NewHttpServer(":8000")
	go httpServer.Run()

	gRPCServer := orders.NewGRPCServer(":9000")
	gRPCServer.Run()
}
