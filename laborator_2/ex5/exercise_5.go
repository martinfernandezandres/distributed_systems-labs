package main

import "fmt"

func send(ch chan<- string) {
	ch <- "Hello from send goroutine!"
}

func receive(ch <-chan string) string {
	return <-ch
}

func main() {
	ch := make(chan string)

	go send(ch)
	result := receive(ch)

	fmt.Println("Main displayed:", result)
}
