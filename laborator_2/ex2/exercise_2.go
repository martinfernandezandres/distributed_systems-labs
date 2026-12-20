package main

import "fmt"

func main() {
	ch := make(chan string)
	done := make(chan bool)

	go func() {
		msg := <-ch
		fmt.Println("Received in goroutine:", msg)
		done <- true
	}()

	ch <- "salut"
	<-done
}
