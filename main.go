package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Bank struct {
	Balance int
}

func (b *Bank) Deposit(amount int) {
	time.Sleep(time.Duration(rand.Intn(5)) * time.Millisecond)
	b.Balance += amount
}

func (b *Bank) Withdraw(amount int) {
	time.Sleep(time.Duration(rand.Intn(5)) * time.Millisecond)
	if b.Balance >= amount {
		b.Balance -= amount
	}
}

func main() {
	bank := &Bank{Balance: 100}

	for i := 0; i < 500; i++ {
		go bank.Deposit(10)
		go bank.Withdraw(10)
	}

	//TODO: remove sleep statement and use WaitGroup
	time.Sleep(2 * time.Second)

	fmt.Println("🏁 Final balance (no protection):", bank.Balance)
}
