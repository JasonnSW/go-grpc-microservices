.PHONY: gen run-orders run-kitchen

gen:
	buf generate

run-orders:
	go run ./services/orders/cmd

run-kitchen:
	go run ./services/kitchen/cmd
