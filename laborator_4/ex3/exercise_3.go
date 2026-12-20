package main

import (
	"fmt"
	"math"
	"sync"
)

type StateReport struct {
	nodeIdx int
	value   float64
}

func avgNode(
	idx int,
	initialVote float64,
	inChans []<-chan float64,
	outChans []chan<- float64,
	reportCh chan<- StateReport,
	nextRoundCh <-chan bool,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	x := initialVote
	degree := float64(len(inChans))

	for {
		// 1. Transmission: send current state to all neighbors
		for _, out := range outChans {
			out <- x
		}

		// 2. Reception: gather states from all in-neighbors
		sumNeighbors := 0.0
		for _, in := range inChans {
			sumNeighbors += <-in
		}

		// 3. Local update: arithmetic mean with self and neighbors
		x = (x + sumNeighbors) / (degree + 1.0)

		// Report updated value to check global stopping criterion
		reportCh <- StateReport{nodeIdx: idx, value: x}

		// Wait for coordinator signal to continue or terminate
		if !<-nextRoundCh {
			break
		}
	}

	decision := 0
	if x > 0.5 {
		decision = 1
	}
	fmt.Printf("Node %d (init=%.0f) -> Converged: %.6f | Majority Vote: %d\n",
		idx, initialVote, x, decision)
}

func main() {
	// Initial binary votes: three 1s and two 0s -> exact mean = 0.6 (> 0.5 => Majority = 1)
	votes := []float64{1, 0, 1, 1, 0}
	n := len(votes)

	// Bidirectional ring (regular undirected graph, degree = 2 -> doubly stochastic matrix)
	adj := [][]int{
		{4, 1},
		{0, 2},
		{1, 3},
		{2, 4},
		{3, 0},
	}

	inChans := make([][]<-chan float64, n)
	outChans := make([][]chan<- float64, n)

	for u := 0; u < n; u++ {
		for _, v := range adj[u] {
			ch := make(chan float64, 2)
			outChans[u] = append(outChans[u], ch)
			inChans[v] = append(inChans[v], ch)
		}
	}

	reportCh := make(chan StateReport, n)
	controlChans := make([]chan bool, n)
	for i := range n {
		controlChans[i] = make(chan bool, 1)
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go avgNode(i, votes[i], inChans[i], outChans[i], reportCh, controlChans[i], &wg)
	}

	const epsilon = 1e-6
	values := make([]float64, n)
	rounds := 0

	for {
		rounds++
		for i := 0; i < n; i++ {
			rep := <-reportCh
			values[rep.nodeIdx] = rep.value
		}

		minVal, maxVal := values[0], values[0]
		for _, v := range values[1:] {
			minVal = math.Min(minVal, v)
			maxVal = math.Max(maxVal, v)
		}

		converged := (maxVal - minVal) < epsilon
		for i := 0; i < n; i++ {
			controlChans[i] <- !converged
		}

		if converged {
			fmt.Printf("Converged in %d rounds (max - min = %.2e < %.0e)\n",
				rounds, maxVal-minVal, epsilon)
			break
		}
	}

	wg.Wait()
}
