package main

import (
	"fmt"
	"time"
)

func worker(done chan<- bool) {
	fmt.Println("Worker: processing task...")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("Worker: task completed.")
	done <- true
}

func main() {
	done := make(chan bool)
	go worker(done)

	<-done
	fmt.Println("Main: worker finished, exiting.")
}
