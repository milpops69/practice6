package main

import "fmt"

func main() {
	fmt.Println("случаи работы с каналами")

	RunCloseCases()
	RunSendCases()
	RunReceiveCases()
}
