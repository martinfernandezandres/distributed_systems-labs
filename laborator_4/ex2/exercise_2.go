package main

import (
	"fmt"
	"sync"
)

// Computes the diameter of a strongly connected directed graph using BFS
func graphDiameter(adj [][]int) int {
	n := len(adj)
	maxDist := 0

	for start := 0; start < n; start++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[start] = 0
		queue := []int{start}

		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			for _, next := range adj[curr] {
				if dist[next] == -1 {
					dist[next] = dist[curr] + 1
					if dist[next] > maxDist {
						maxDist = dist[next]
					}
					queue = append(queue, next)
				}
			}
		}
	}
	return maxDist
}

func graphNode(idx, id, rounds int, inChans []<-chan int, outChans []chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	maxID := id
	for r := 0; r < rounds; r++ {
		// 1. Send current maxID along all outgoing edges
		for _, out := range outChans {
			out <- maxID
		}

		// 2. Receive from all incoming edges and update maxID
		for _, in := range inChans {
			received := <-in
			if received > maxID {
				maxID = received
			}
		}
	}

	if maxID == id {
		fmt.Printf("Node %d (ID=%d): LEADER (max_id=%d)\n", idx, id, maxID)
	} else {
		fmt.Printf("Node %d (ID=%d): non-leader (max_id=%d)\n", idx, id, maxID)
	}
}

func main() {
	ids := []int{14, 42, 7, 95, 23}
	// Strongly connected directed graph (adjacency list)
	adj := [][]int{
		{1, 2}, // 0 -> 1, 2
		{3},    // 1 -> 3
		{1, 4}, // 2 -> 1, 4
		{4},    // 3 -> 4
		{0},    // 4 -> 0
	}

	n := len(ids)
	rounds := graphDiameter(adj)
	fmt.Printf("Graph diameter (synchronous rounds): %d\n", rounds)

	inChans := make([][]<-chan int, n)
	outChans := make([][]chan<- int, n)

	// Create one buffered channel per directed edge
	for u := 0; u < n; u++ {
		for _, v := range adj[u] {
			ch := make(chan int, rounds)
			outChans[u] = append(outChans[u], ch)
			inChans[v] = append(inChans[v], ch)
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go graphNode(i, ids[i], rounds, inChans[i], outChans[i], &wg)
	}
	wg.Wait()
}
