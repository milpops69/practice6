package main

import (
	"fmt"
	"time"
)

func RunSendCases() {
	fmt.Println("\n*send*")

	// nil = блокируется
	var nilCh chan int
	go func() { nilCh <- 1 }()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("send(nil): заблокировалась")

	// closed = panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("send(closed):", r)
			}
		}()
		c := make(chan int, 1)
		close(c)
		c <- 1
	}()

	// normal = ok
	c := make(chan int, 1)
	c <- 42
	fmt.Println("send(normal): отправили", <-c)
}
