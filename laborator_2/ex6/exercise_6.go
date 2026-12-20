package main

import (
	"fmt"
	"math/rand"
	"time"
)

func robot(id int, finish chan<- string) {
	distance := 100
	for pos := 0; pos < distance; pos += 10 {
		time.Sleep(time.Duration(rand.Intn(50)+10) * time.Millisecond)
	}
	finish <- fmt.Sprintf("Robot %d", id)
}

func main() {
	finish1 := make(chan string, 1)
	finish2 := make(chan string, 1)

	go robot(1, finish1)
	go robot(2, finish2)

	select {
	case winner := <-finish1:
		fmt.Println("Winner is:", winner)
	case winner := <-finish2:
		fmt.Println("Winner is:", winner)
	}
}
