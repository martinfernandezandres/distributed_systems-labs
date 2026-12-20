package main

import (
	"fmt"
	"math/rand"
	"time"
)

// stores the deviation from real time
type Clock struct{ offset time.Duration }

func (c *Clock) Now() time.Time { return time.Now().Add(c.offset) }

// Calculates the offset theta and round-trip delta
func estimate(t1, t2, t3, t4 time.Time) (theta, delta time.Duration) {
	theta = (t2.Sub(t1) + t3.Sub(t4)) / 2
	delta = t4.Sub(t1) - t3.Sub(t2)
	return theta, delta
}

func measure(c_clock, s_clock *Clock) (theta, delta time.Duration) {
	// Request
	t1 := c_clock.Now()
	time.Sleep(3*time.Millisecond + time.Duration(rand.Intn(10))*time.Millisecond)
	t2 := s_clock.Now()

	// Processing between 5 and 20 ms
	time.Sleep(5*time.Millisecond + time.Duration(rand.Intn(20))*time.Millisecond)
	t3 := s_clock.Now()

	// Response
	time.Sleep(3*time.Millisecond + time.Duration(rand.Intn(10))*time.Millisecond)
	t4 := c_clock.Now()

	return estimate(t1, t2, t3, t4)
}

func main() {
	initialOffset := 500 * time.Millisecond
	serverClock := &Clock{offset: 0}

	// --- Part (a): Single measurement ---
	clientClockA := &Clock{offset: initialOffset}
	thetaA, deltaA := measure(clientClockA, serverClock)
	clientClockA.offset += thetaA

	fmt.Println("=== Part (a): Single Request/Response ===")
	fmt.Printf("Initial offset:   %v\n", initialOffset)
	fmt.Printf("Estimated theta:  %v | Round-trip delta: %v\n", thetaA, deltaA)
	fmt.Printf("Adjusted offset:  %v (Decreased: %t)\n\n",
		clientClockA.offset, clientClockA.offset.Abs() < initialOffset.Abs())

	// --- Part (b): 10 repetitions with the same initial offset ---
	var minDelta time.Duration
	var bestTheta time.Duration

	for i := 0; i < 10; i++ {
		clientClockB := &Clock{offset: initialOffset}
		theta, delta := measure(clientClockB, serverClock)

		if i == 0 || delta < minDelta {
			minDelta = delta
			bestTheta = theta
		}
	}

	adjustedOffsetB := initialOffset + bestTheta

	fmt.Println("=== Part (b): Best of 10 Samples (Minimum Delta) ===")
	fmt.Printf("Minimum delta:    %v\n", minDelta)
	fmt.Printf("Corresponding θ:  %v\n", bestTheta)
	fmt.Printf("Adjusted offset:  %v\n\n", adjustedOffsetB)

	fmt.Println("=== Comparison (a) vs (b) ===")
	fmt.Printf("Residual error in (a): %v\n", clientClockA.offset.Abs())
	fmt.Printf("Residual error in (b): %v (lower delta yields better synchronization)\n", adjustedOffsetB.Abs())
}
