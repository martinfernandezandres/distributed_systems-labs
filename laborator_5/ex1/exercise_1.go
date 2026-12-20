package main

import (
	"fmt"
	"math"
	"os"
	"sync"
)

const (
	maxRobots     = 50
	commRadius    = 16.0 // Communication radius to build the dynamic neighbor graph
	epsilon       = 1e-5 // Distance threshold to compress identical positions
	maxIterations = 1000 // Safety limit against disconnected clusters
)

type Point struct {
	X float64
	Y float64
}

func distance(a, b Point) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y)
}

// Reads initial robot coordinates from file
func loadPositions(filename string) ([]Point, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var n int
	if _, err := fmt.Fscan(file, &n); err != nil {
		return nil, fmt.Errorf("failed to read number of robots: %w", err)
	}
	if n <= 0 || n > maxRobots {
		return nil, fmt.Errorf("number of robots must be between 1 and %d (got %d)", maxRobots, n)
	}

	positions := make([]Point, n)
	for i := 0; i < n; i++ {
		if _, err := fmt.Fscan(file, &positions[i].X, &positions[i].Y); err != nil {
			return nil, fmt.Errorf("failed to read coordinates for robot %d: %w", i, err)
		}
	}
	return positions, nil
}

// Rebuilds adjacency list based on current positions and communication radius
func buildGraph(positions []Point, radius float64) [][]int {
	n := len(positions)
	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if distance(positions[i], positions[j]) <= radius {
				adj[i] = append(adj[i], j)
				adj[j] = append(adj[j], i)
			}
		}
	}
	return adj
}

// Merges positions that are within epsilon distance into a single active robot
func compressPositions(positions []Point, eps float64) []Point {
	var unique []Point
	for _, p := range positions {
		merged := false
		for _, u := range unique {
			if distance(p, u) < eps {
				merged = true
				break
			}
		}
		if !merged {
			unique = append(unique, p)
		}
	}
	return unique
}

// Executes one Look-Compute-Move (LCM) cycle for a single robot
func robotLCM(
	pos Point,
	inCh <-chan Point,
	outChans []chan<- Point,
	nextPosCh chan<- Point,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	// 1. LOOK: send own position to all neighbors and receive theirs
	for _, out := range outChans {
		out <- pos
	}

	sumX, sumY := pos.X, pos.Y
	neighborCount := len(outChans)
	for i := 0; i < neighborCount; i++ {
		neighborPos := <-inCh
		sumX += neighborPos.X
		sumY += neighborPos.Y
	}

	// 2. COMPUTE & 3. MOVE: average between self and neighbors
	total := float64(1 + neighborCount)
	newPos := Point{
		X: sumX / total,
		Y: sumY / total,
	}

	nextPosCh <- newPos
}

func main() {
	robots, err := loadPositions("input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Loaded %d robots: %v\n", len(robots), robots)

	// Compress any initially overlapping robots
	robots = compressPositions(robots, epsilon)

	iter := 0
	for len(robots) > 1 && iter < maxIterations {
		iter++
		n := len(robots)

		// Rebuild graph at every iteration as distances change
		adj := buildGraph(robots, commRadius)

		inChans := make([]chan Point, n)
		for i := 0; i < n; i++ {
			inChans[i] = make(chan Point, len(adj[i]))
		}

		nextPosCh := make(chan Point, n)
		var wg sync.WaitGroup

		for i := 0; i < n; i++ {
			outChans := make([]chan<- Point, len(adj[i]))
			for k, neighborIdx := range adj[i] {
				outChans[k] = inChans[neighborIdx]
			}

			wg.Add(1)
			go robotLCM(robots[i], inChans[i], outChans, nextPosCh, &wg)
		}

		wg.Wait()
		close(nextPosCh)

		updated := make([]Point, 0, n)
		for p := range nextPosCh {
			updated = append(updated, p)
		}

		// Compress identical positions within floating-point tolerance
		robots = compressPositions(updated, epsilon)
	}

	if len(robots) == 1 {
		fmt.Printf("Rendezvous achieved in %d iterations at (%.4f, %.4f)\n",
			iter, robots[0].X, robots[0].Y)
	} else {
		fmt.Printf("Stopped after %d iterations with %d separate clusters: %v\n",
			iter, len(robots), robots)
	}
}
