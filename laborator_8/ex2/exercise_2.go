package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	Kind  string // "R1", "R2", "W1", "W2_REQ", "W2_ACK", "SET_PRIMARY", "W3", "W4", "W5", "SYNC", "SYNC_DONE", "STOP"
	From  int
	Value int
}

func runLocalWriteNode(
	id int,
	n int,
	nodeChans []chan Message,
	clientCh chan<- Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	localX := 0
	primaryID := 0
	inbox := nodeChans[id]

	for msg := range inbox {
		switch msg.Kind {
		case "STOP":
			return

		case "R1":
			// R1 -> R2: local read (may return stale value before SYNC)
			clientCh <- Message{Kind: "R2", From: id, Value: localX}

		case "W1":
			// If not current primary, request ownership and latest value of x (W2)
			if id != primaryID {
				nodeChans[primaryID] <- Message{Kind: "W2_REQ", From: id}
				transfer := <-inbox // Receive W2_ACK with latest x
				localX = transfer.Value
				primaryID = id

				// Inform all other nodes of the new primary replica
				for peer := 0; peer < n; peer++ {
					if peer != id {
						nodeChans[peer] <- Message{Kind: "SET_PRIMARY", From: id, Value: id}
					}
				}
			}

			// W3: perform write locally and confirm immediately without updating backups
			localX = msg.Value
			clientCh <- Message{Kind: "W3", From: id}

		case "W2_REQ":
			// Old primary transfers object x and coordination right to new primary
			primaryID = msg.From
			nodeChans[msg.From] <- Message{Kind: "W2_ACK", From: id, Value: localX}

		case "SET_PRIMARY":
			primaryID = msg.Value

		case "SYNC":
			// W4: current primary propagates its value to all backup replicas
			for peer := 0; peer < n; peer++ {
				if peer != id {
					nodeChans[peer] <- Message{Kind: "W4", From: id, Value: localX}
				}
			}
			// W5: wait for ACK from all backup replicas
			for acks := 0; acks < n-1; acks++ {
				<-inbox
			}
			clientCh <- Message{Kind: "SYNC_DONE", From: id}

		case "W4":
			// Backup updates local copy and sends W5 ACK to current primary
			localX = msg.Value
			nodeChans[msg.From] <- Message{Kind: "W5", From: id}
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Input error:", err)
		return
	}
	if len(lines) < 1 {
		fmt.Println("Invalid input: missing header")
		return
	}

	header := strings.Fields(lines[0])
	n, _ := strconv.Atoi(header[0])
	m, _ := strconv.Atoi(header[1])

	nodeChans := make([]chan Message, n)
	for i := 0; i < n; i++ {
		nodeChans[i] = make(chan Message, n*2)
	}
	clientCh := make(chan Message, 1)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go runLocalWriteNode(i, n, nodeChans, clientCh, &wg)
	}

	currentPrimary := 0

	for opIdx := 1; opIdx <= m && opIdx < len(lines); opIdx++ {
		parts := strings.Fields(lines[opIdx])
		switch parts[0] {
		case "R":
			id, _ := strconv.Atoi(parts[1])
			nodeChans[id] <- Message{Kind: "R1"}
			reply := <-clientCh
			fmt.Println(reply.Value)

		case "W":
			id, _ := strconv.Atoi(parts[1])
			val, _ := strconv.Atoi(parts[2])
			nodeChans[id] <- Message{Kind: "W1", Value: val}
			<-clientCh // Wait for W3 local confirmation
			currentPrimary = id

		case "SYNC":
			nodeChans[currentPrimary] <- Message{Kind: "SYNC"}
			<-clientCh // Wait for W5 acknowledgments from all backups
		}
	}

	for i := 0; i < n; i++ {
		nodeChans[i] <- Message{Kind: "STOP"}
	}
	wg.Wait()
}
