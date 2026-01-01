package types

import (
	"context"

	orders "github.com/JasonnSW/microservices-testing/services/common/genproto/protobuf"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *orders.Order) error
	GetOrders(ctx context.Context) []*orders.Order
}
