package orders

import (
	"log"
	"net/http"

	handler "github.com/JasonnSW/microservices-testing/services/orders/handler/orders"
	"github.com/JasonnSW/microservices-testing/services/orders/services"
)

type httpServer struct {
	addr string
}

func NewHttpServer(addr string) *httpServer {
	return &httpServer{addr: addr}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()

	orderService := services.NewOrderService()
	orderHandler := handler.NewHttpOrdersHandler(orderService)
	orderHandler.RegisterRouter(router)

	log.Println("Starting server on", s.addr)

	return http.ListenAndServe(s.addr, router)
}
