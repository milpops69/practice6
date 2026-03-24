package main

import "fmt"

func RunCloseCases() {
	fmt.Println("\n*close*")

	// nil = panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("close(nil):", r)
			}
		}()
		var c chan int
		close(c)
	}()

	// closed = panic
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("close(closed):", r)
			}
		}()
		c := make(chan int)
		close(c)
		close(c)
	}()

	// normal channel = ok
	c := make(chan int)
	close(c)
	fmt.Println("close(normal): ok")
}
