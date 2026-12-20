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
	Kind  string // "R1", "R2", "W1", "W2", "W3", "W4", "W5", "DONE", "STOP"
	From  int
	Value int
}

func runRemoteWriteNode(
	id int,
	n int,
	nodeChans []chan Message,
	clientCh chan<- Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	localX := 0
	inbox := nodeChans[id]

	for msg := range inbox {
		switch msg.Kind {
		case "STOP":
			return

		case "R1":
			// R1 -> R2: immediate local read
			clientCh <- Message{Kind: "R2", From: id, Value: localX}

		case "W1":
			if id == 0 {
				// Primary received write directly from client
				localX = msg.Value
				for peer := 1; peer < n; peer++ {
					nodeChans[peer] <- Message{Kind: "W3", From: 0, Value: localX}
				}
				for acks := 0; acks < n-1; acks++ {
					<-inbox // Wait for W4 ACK from each backup
				}
				clientCh <- Message{Kind: "DONE", From: 0}
			} else {
				// W1 -> W2: forward write request to primary node 0
				nodeChans[0] <- Message{Kind: "W2", From: id, Value: msg.Value}
			}

		case "W2":
			// Primary node 0 handles forwarded write from backup node
			localX = msg.Value
			for peer := 1; peer < n; peer++ {
				nodeChans[peer] <- Message{Kind: "W3", From: 0, Value: localX}
			}
			for acks := 0; acks < n-1; acks++ {
				<-inbox // Wait for W4 ACK from all backups
			}
			// W5: confirm completion back to initiating node
			nodeChans[msg.From] <- Message{Kind: "W5", From: 0}

		case "W3":
			// Backup replica updates local state and sends W4 ACK to primary
			localX = msg.Value
			nodeChans[0] <- Message{Kind: "W4", From: id}

		case "W5":
			// Initiating node confirms to client that blocking write finished
			clientCh <- Message{Kind: "DONE", From: id}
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
		go runRemoteWriteNode(i, n, nodeChans, clientCh, &wg)
	}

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
			<-clientCh // Block until W5 reaches the initiating node
		}
	}

	for i := 0; i < n; i++ {
		nodeChans[i] <- Message{Kind: "STOP"}
	}
	wg.Wait()
}
