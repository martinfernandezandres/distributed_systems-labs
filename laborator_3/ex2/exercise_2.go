package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

type LamportClock struct{ counter int }

// increments the counter
func (l *LamportClock) Tick() {
	l.counter++
}

func (l *LamportClock) Send() {
	l.counter++
}

func (l *LamportClock) Receive(ts int) {
	l.counter = max(l.counter, ts) + 1
}

type Message struct{ sender, ts int }

type Event struct {
	process          int
	internal_counter int
	kind             string // "internal", "send", "recv"
}

// returns true if a precedes b (Lamport total order)
func less(a, b Event) bool {
	if a.internal_counter != b.internal_counter {
		return a.internal_counter < b.internal_counter
	}
	return a.process < b.process
}

func node(id int, inCh <-chan Message, outCh chan<- Message, results chan<- []Event) {
	clock := &LamportClock{counter: 0}
	var localEvents []Event

	// 1. Random internal events before sending
	preTicks := rand.Intn(3) + 1
	for i := 0; i < preTicks; i++ {
		time.Sleep(time.Duration(rand.Intn(30)+10) * time.Millisecond)
		clock.Tick()
		localEvents = append(localEvents, Event{
			process:          id,
			internal_counter: clock.counter,
			kind:             "internal",
		})
	}

	// 2. Send message to the next node in the ring
	clock.Send()
	localEvents = append(localEvents, Event{
		process:          id,
		internal_counter: clock.counter,
		kind:             "send",
	})
	outCh <- Message{sender: id, ts: clock.counter}

	// 3. Receive message from the previous node in the ring
	msg := <-inCh
	clock.Receive(msg.ts)
	localEvents = append(localEvents, Event{
		process:          id,
		internal_counter: clock.counter,
		kind:             "recv",
	})

	// 4. Random internal events after receiving
	postTicks := rand.Intn(2) + 1
	for i := 0; i < postTicks; i++ {
		time.Sleep(time.Duration(rand.Intn(30)+10) * time.Millisecond)
		clock.Tick()
		localEvents = append(localEvents, Event{
			process:          id,
			internal_counter: clock.counter,
			kind:             "internal",
		})
	}

	results <- localEvents
}

func main() {
	// Buffered channels prevent deadlock in the ring P1 -> P2 -> P3 -> P1
	ch1to2 := make(chan Message, 1)
	ch2to3 := make(chan Message, 1)
	ch3to1 := make(chan Message, 1)
	results := make(chan []Event, 3)

	go node(1, ch3to1, ch1to2, results)
	go node(2, ch1to2, ch2to3, results)
	go node(3, ch2to3, ch3to1, results)

	var allEvents []Event
	for i := 0; i < 3; i++ {
		allEvents = append(allEvents, <-results...)
	}

	// Sort all recorded events in ascending Lamport order
	sort.Slice(allEvents, func(i, j int) bool {
		return less(allEvents[i], allEvents[j])
	})

	fmt.Println("Sorted Lamport Events:")
	for _, ev := range allEvents {
		fmt.Printf("Clock: %2d | Process: P%d | Kind: %-8s\n",
			ev.internal_counter, ev.process, ev.kind)
	}
}
