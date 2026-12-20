package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Coord struct {
	X int
	Y int
}

func runRobot(id int, path []Coord, outCh chan<- Coord, inCh <-chan Coord, observer chan<- string) {
	// 1. Traverse path and send 2D coordinates to the peer robot
	for _, pos := range path {
		time.Sleep(time.Duration(rand.Intn(100)+50) * time.Millisecond)
		fmt.Printf("Robot %d moved to (%d, %d)\n", id, pos.X, pos.Y)
		outCh <- pos
	}

	// 2. Notify the other robot that it has stopped
	fmt.Printf("Robot %d finished its path and stopped.\n", id)
	close(outCh)

	// 3. Read all received positions until the peer stops
	for otherPos := range inCh {
		fmt.Printf("Robot %d received peer position: (%d, %d)\n", id, otherPos.X, otherPos.Y)
	}

	// 4. Report completion to the observer (main)
	observer <- fmt.Sprintf("Robot %d has completed its task.", id)
}

func main() {
	path1 := []Coord{{0, 0}, {1, 2}, {2, 4}, {3, 6}}
	path2 := []Coord{{10, 10}, {8, 9}, {6, 8}, {4, 7}}

	ch1to2 := make(chan Coord, len(path1))
	ch2to1 := make(chan Coord, len(path2))
	observer := make(chan string, 2)

	go runRobot(1, path1, ch1to2, ch2to1, observer)
	go runRobot(2, path2, ch2to1, ch1to2, observer)

	fmt.Println(<-observer)
	fmt.Println(<-observer)
	fmt.Println("Observer: Both robots finished.")
}
