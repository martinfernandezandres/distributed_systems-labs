package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		ch <- "First message"
		ch <- "Second message"
	}()

	fmt.Println("Main received:", <-ch)
	fmt.Println("Main received:", <-ch)
}
