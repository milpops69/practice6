package main

import (
	"fmt"
	"time"
)

func RunReceiveCases() {
	fmt.Println("\n*receive*")

	// nil = блокируется
	var nilCh chan int
	go func() { <-nilCh }()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("receive(nil): заблокировалась")

	// closed = не блокирует
	c := make(chan int, 2)
	c <- 10
	c <- 20
	close(c)
	v, ok := <-c
	fmt.Println("receive(closed) есть данные:", v, ok)
	v, ok = <-c
	fmt.Println("receive(closed) есть данные:", v, ok)
	v, ok = <-c
	fmt.Println("receive(closed) пусто:", v, ok)

	// normal = ok
	ch := make(chan int, 1)
	ch <- 99
	v, ok = <-ch
	fmt.Println("receive(normal):", v, ok)
}
