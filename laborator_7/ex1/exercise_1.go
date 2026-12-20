package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Message represents a message transmitted between nodes in Round 1 or 2
type Message struct {
	SenderID int
	Round    int // 1 for current state, 2 for Tie value
	Value    int // 0 or 1
}

type Node struct {
	id          int
	x           int // current state x_i(t)
	s           int
	n           int  // number of nodes in the system
	isByzantine bool // behavior at the current iteration
	inbox       chan Message
}

// Honest broadcast of current state in Round 1
func (node *Node) BcastState(nodes []*Node) {
	for _, peer := range nodes {
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    1,
			Value:    node.x,
		}
	}
}

// Malicious broadcast in Round 1: sends random/contradictory binary values to each recipient
func (node *Node) MaliciousBcastState(nodes []*Node) {
	for _, peer := range nodes {
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    1,
			Value:    rand.Intn(2),
		}
	}
}

// Honest broadcast of Tie value by the phase leader in Round 2
func (node *Node) BcastTie(nodes []*Node, tieVal int) {
	for _, peer := range nodes {
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    2,
			Value:    tieVal,
		}
	}
}

// Malicious broadcast in Round 2: phase leader sends contradictory Tie values
func (node *Node) MaliciousBcastTie(nodes []*Node) {
	for _, peer := range nodes {
		peer.inbox <- Message{
			SenderID: node.id,
			Round:    2,
			Value:    rand.Intn(2),
		}
	}
}

// Computes Majority(U) and its frequency mult(t)
func computeMajority(votes []int, n int) (int, int) {
	ones := 0
	for _, v := range votes {
		if v == 1 {
			ones++
		}
	}
	zeros := n - ones
	if ones >= n/2+1 {
		return 1, ones
	}
	return 0, zeros
}

// Reads n, s, and initial binary states from standard input
func readInput() (int, int, []int, error) {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, nil, err
	}
	if len(lines) < 2 {
		return 0, 0, nil, fmt.Errorf("expected 2 lines of input (n s and initial states)")
	}

	header := strings.Fields(lines[0])
	if len(header) < 2 {
		return 0, 0, nil, fmt.Errorf("first line must contain n and s")
	}
	n, err := strconv.Atoi(header[0])
	if err != nil {
		return 0, 0, nil, err
	}
	s, err := strconv.Atoi(header[1])
	if err != nil {
		return 0, 0, nil, err
	}
	if n <= 4*s {
		return 0, 0, nil, fmt.Errorf("ByzFlood requires n > 4s (got n=%d, s=%d)", n, s)
	}

	valFields := strings.Fields(lines[1])
	if len(valFields) != n {
		return 0, 0, nil, fmt.Errorf("expected %d initial values, got %d", n, len(valFields))
	}

	values := make([]int, n)
	for i, f := range valFields {
		v, err := strconv.Atoi(f)
		if err != nil || (v != 0 && v != 1) {
			return 0, 0, nil, fmt.Errorf("invalid binary value at index %d: %s", i, f)
		}
		values[i] = v
	}

	return n, s, values, nil
}

func runByzNode(
	node *Node,
	nodes []*Node,
	r1Start <-chan int,
	r2Start <-chan int,
	wg *sync.WaitGroup,
) {
	var majority, mult int

	// Round 1 loop
	go func() {
		for range r1Start {
			if node.isByzantine {
				node.MaliciousBcastState(nodes)
			} else {
				node.BcastState(nodes)
			}

			votes := make([]int, 0, node.n)
			for i := 0; i < node.n; i++ {
				msg := <-node.inbox
				votes = append(votes, msg.Value)
			}

			majority, mult = computeMajority(votes, node.n)
			wg.Done()
		}
	}()

	// Round 2 loop
	go func() {
		for t := range r2Start {
			leaderID := t % node.n
			if node.id == leaderID {
				if node.isByzantine {
					node.MaliciousBcastTie(nodes)
				} else {
					node.BcastTie(nodes, majority)
				}
			}

			tieMsg := <-node.inbox

			// State update for correct nodes (Byzantine nodes may also mutate arbitrarily)
			if node.isByzantine {
				node.x = rand.Intn(2)
			} else {
				// mult > n/2 + s  <=>  2*mult > n + 2*s
				if 2*mult > node.n+2*node.s {
					node.x = majority
				} else {
					node.x = tieMsg.Value
				}
			}
			wg.Done()
		}
	}()
}

func main() {
	n, s, initialValues, err := readInput()
	if err != nil {
		fmt.Println("Input error:", err)
		return
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:          i,
			x:           initialValues[i],
			s:           s,
			n:           n,
			isByzantine: false,
			inbox:       make(chan Message, n+1),
		}
	}

	// Randomly select s nodes to behave as Byzantine faults
	perm := rand.Perm(n)
	var byzIDs []int
	for i := 0; i < s; i++ {
		nodes[perm[i]].isByzantine = true
		byzIDs = append(byzIDs, perm[i])
	}
	fmt.Printf("System: n=%d, s=%d | Byzantine nodes: %v\n", n, s, byzIDs)

	r1Chans := make([]chan int, n)
	r2Chans := make([]chan int, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		r1Chans[i] = make(chan int, 1)
		r2Chans[i] = make(chan int, 1)
		runByzNode(nodes[i], nodes, r1Chans[i], r2Chans[i], &wg)
	}

	t := 0
	for {
		// Execute Round 1 across all nodes
		wg.Add(n)
		for i := 0; i < n; i++ {
			r1Chans[i] <- t
		}
		wg.Wait()

		// Execute Round 2 across all nodes
		wg.Add(n)
		for i := 0; i < n; i++ {
			r2Chans[i] <- t
		}
		wg.Wait()

		// Stopping condition: if t > s + 1 then return x_i(t + 1)
		if t > s+1 {
			break
		}
		t++
	}

	for i := 0; i < n; i++ {
		close(r1Chans[i])
		close(r2Chans[i])
	}

	// Verify consensus among all correct nodes
	consensus := -1
	allAgree := true
	for _, node := range nodes {
		if !node.isByzantine {
			if consensus == -1 {
				consensus = node.x
			} else if node.x != consensus {
				allAgree = false
			}
		}
	}

	fmt.Printf("Stopped at iteration t=%d | Correct nodes agree: %t\n", t, allAgree)
	fmt.Printf("Final consensus value: %d\n", consensus)
}
