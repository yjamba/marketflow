package main

import (
	"fmt"
	"marketflow/internal/adapter/outbound/exchange"
	"marketflow/internal/domain"
)

func main() {
	updates := make(chan domain.PriceUpdate, 100)

	ex1 := exchange.Adapter{
		Addr:   "127.0.0.1:40101",
		Name:   "exchange1",
		Output: updates,
	}
	if err := ex1.Start(); err != nil {
		panic(err)
	}

	ex2 := exchange.Adapter{
		Addr:   "127.0.0.1:40102",
		Name:   "exchange2",
		Output: updates}
	ex2.Start()

	ex3 := exchange.Adapter{
		Addr:   "127.0.0.1:40103",
		Name:   "exchange3",
		Output: updates}
	ex3.Start()

	for u := range updates {
		fmt.Println("Got update:", u.Symbol, u.Price, u.Time(), u.Exchange)
	}
}
