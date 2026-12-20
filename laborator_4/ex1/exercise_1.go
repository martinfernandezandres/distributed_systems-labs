package main

import (
	"fmt"
	"sync"
)

type Msg struct {
	Value int
	Done  bool // the leader announces that it has been elected
}

// performs the node's internal operations
func node(id int, in <-chan Msg, out chan<- Msg, isLeader *bool, wg *sync.WaitGroup) {
	defer wg.Done()

	// Step 1: Send own ID to the right neighbor
	out <- Msg{Value: id, Done: false}

	// Step 2: Process incoming messages
	for msg := range in {
		if msg.Done {
			// Forward termination signal unless this node is the leader who started it
			if !(*isLeader) {
				out <- msg
			}
			return
		}

		if msg.Value > id {
			out <- msg
		} else if msg.Value == id {
			*isLeader = true
			out <- Msg{Value: id, Done: true}
		}
		// If msg.Value < id, drop the message
	}
}

// returns the leader's id
func RingFlooding(ids []int) int {
	n := len(ids)
	if n == 0 {
		return -1
	}

	channels := make([]chan Msg, n)
	for i := range n {
		channels[i] = make(chan Msg, n)
	}

	leaders := make([]bool, n)
	var wg sync.WaitGroup

	for i := range n {
		wg.Add(1)
		inCh := channels[i]
		outCh := channels[(i+1)%n]
		go node(ids[i], inCh, outCh, &leaders[i], &wg)
	}

	wg.Wait()

	for i, elected := range leaders {
		if elected {
			return ids[i]
		}
	}
	return -1
}

func main() {
	ids := []int{15, 42, 7, 99, 23, 64}
	fmt.Println("Ring node IDs:", ids)

	leaderID := RingFlooding(ids)
	fmt.Println("Elected Leader ID:", leaderID)
}
