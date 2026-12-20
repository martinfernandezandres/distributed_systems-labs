package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		// BFS from node src
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1 // we have a node that cannot be reached from src
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

// Info represents an (id, value) pair stored in a node's memory.
type Info struct {
	ID    int
	Value int
}

// Memory is a set of tokens (union is done by insertion).
type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
}

// Parses n, s, initial tokens, and adjacency lists from standard input
func readInput() (int, int, []int, [][]int, error) {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, nil, nil, err
	}
	if len(lines) < 2 {
		return 0, 0, nil, nil, fmt.Errorf("invalid input: expected at least 2 lines")
	}

	header := strings.Fields(lines[0])
	n, err := strconv.Atoi(header[0])
	if err != nil {
		return 0, 0, nil, nil, err
	}
	s, err := strconv.Atoi(header[1])
	if err != nil {
		return 0, 0, nil, nil, err
	}

	tokenFields := strings.Fields(lines[1])
	if len(tokenFields) != n {
		return 0, 0, nil, nil, fmt.Errorf("expected %d tokens, got %d", n, len(tokenFields))
	}
	tokens := make([]int, n)
	for i, f := range tokenFields {
		tokens[i], err = strconv.Atoi(f)
		if err != nil {
			return 0, 0, nil, nil, err
		}
	}

	if len(lines) < 2+n {
		return 0, 0, nil, nil, fmt.Errorf("expected %d adjacency lines, got %d", n, len(lines)-2)
	}
	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		neighborFields := strings.Fields(lines[2+i])
		for _, nf := range neighborFields {
			v, err := strconv.Atoi(nf)
			if err != nil {
				return 0, 0, nil, nil, err
			}
			adj[i] = append(adj[i], v)
		}
	}

	return n, s, tokens, adj, nil
}

// Executes one synchronous iteration for an alive node goroutine
func runNodeWorker(
	node *Node,
	inChans []<-chan []Info,
	outChans []chan<- []Info,
	stepCh <-chan bool, // true = run iteration, false = crash now
	roundWG *sync.WaitGroup,
) {
	for alive := range stepCh {
		if !alive {
			// Crash fault: close outgoing channels so neighbors do not block, and stop forever
			for _, out := range outChans {
				close(out)
			}
			roundWG.Done()
			return
		}

		// 1. Send M_i(t) to all outgoing neighbors
		snapshot := make([]Info, 0, len(node.M))
		for info := range node.M {
			snapshot = append(snapshot, info)
		}
		for _, out := range outChans {
			out <- snapshot
		}

		// 2. Receive M_j(t) from all incoming neighbors and compute union U
		var union []Info
		for _, in := range inChans {
			if received, ok := <-in; ok {
				union = append(union, received...)
			}
		}

		// 3. Store received messages: M_i(t + 1) = M_i(t) U U
		for _, info := range union {
			node.M[info] = struct{}{}
		}

		roundWG.Done()
	}
}

func main() {
	n, s, tokens, adj, err := readInput()
	if err != nil {
		fmt.Println("Input error:", err)
		return
	}

	diam := diametru(adj)
	if diam == -1 {
		fmt.Println("Error: graph is not strongly connected (diameter = -1).")
		return
	}

	// Initialize nodes with M_i(0) = {(i, v_i)}
	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		mem := make(Memory)
		mem[Info{ID: i, Value: tokens[i]}] = struct{}{}
		nodes[i] = &Node{
			ID:        i,
			Neighbors: adj[i],
			M:         mem,
		}
	}

	// Build directed edge channels
	inChans := make([][]<-chan []Info, n)
	outChans := make([][]chan<- []Info, n)
	for u := 0; u < n; u++ {
		for _, v := range adj[u] {
			ch := make(chan []Info, 1)
			outChans[u] = append(outChans[u], ch)
			inChans[v] = append(inChans[v], ch)
		}
	}

	stepChans := make([]chan bool, n)
	crashed := make([]bool, n)
	var roundWG sync.WaitGroup

	for i := 0; i < n; i++ {
		stepChans[i] = make(chan bool, 1)
		go runNodeWorker(nodes[i], inChans[i], outChans[i], stepChans[i], &roundWG)
	}

	crashedCount := 0
	t := 0

	for {
		// Randomly decide whether a node crashes in this iteration (up to s faults)
		// Starting at t >= 1 lets all nodes broadcast their initial value at t = 0
		if t >= 1 && crashedCount < s && rand.Float64() < 0.35 {
			var aliveNodes []int
			for i := 0; i < n; i++ {
				if !crashed[i] {
					aliveNodes = append(aliveNodes, i)
				}
			}
			if len(aliveNodes) > 0 {
				victim := aliveNodes[rand.Intn(len(aliveNodes))]
				crashed[victim] = true
				crashedCount++
				fmt.Printf("[Iteration %d] Crash fault injected on node %d\n", t, victim)
				roundWG.Add(1)
				stepChans[victim] <- false
				roundWG.Wait()
			}
		}

		// Run synchronous round for all remaining alive nodes
		for i := 0; i < n; i++ {
			if !crashed[i] {
				roundWG.Add(1)
				stepChans[i] <- true
			}
		}
		roundWG.Wait()

		// 4. Stopping condition: if t > (s + 1) * diam(G): Return M_i(t + 1)
		if t > (s+1)*diam {
			break
		}

		// 5. t := t + 1
		t++
	}

	// Cleanly shut down remaining goroutines
	for i := 0; i < n; i++ {
		if !crashed[i] {
			close(stepChans[i])
		}
	}

	// Pick any correct (non-crashed) node to display its memory
	var correctNode *Node
	for i := 0; i < n; i++ {
		if !crashed[i] {
			correctNode = nodes[i]
			break
		}
	}

	if correctNode == nil {
		fmt.Println("No correct nodes remaining.")
		return
	}

	result := make([]Info, 0, len(correctNode.M))
	for info := range correctNode.M {
		result = append(result, info)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	fmt.Printf("Graph diameter: %d\n", diam)
	fmt.Printf("Stopped at iteration: %d\n", t)
	fmt.Printf("Final memory of correct node %d:\n", correctNode.ID)
	for idx, info := range result {
		if idx > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("(%d, %d)", info.ID, info.Value)
	}
	fmt.Println()
}
