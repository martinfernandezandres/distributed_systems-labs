package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type OpType string

const (
	OpIns  OpType = "INS"
	OpDel  OpType = "DEL"
	OpNoop OpType = "NOOP"
)

type Operation struct {
	Type     OpType
	Pos      int
	Char     rune
	ClientID int
}

type Message struct {
	Kind     string // "LOCAL_OP", "READ", "SYNC_CLIENT", "OP_TO_SERVER", "OP_FROM_SERVER", "ACK", "STOP"
	SenderID int
	Op       Operation
	Text     string
}

// Inclusion Transformation: transforms o1 against concurrent operation o2
func IT(o1, o2 Operation) Operation {
	if o1.Type == OpNoop || o2.Type == OpNoop {
		return o1
	}

	res := o1

	switch o1.Type {
	case OpIns:
		switch o2.Type {
		case OpIns:
			if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ClientID < o1.ClientID) {
				res.Pos++
			}
		case OpDel:
			if o2.Pos < o1.Pos {
				res.Pos--
			}
		}

	case OpDel:
		switch o2.Type {
		case OpIns:
			if o2.Pos <= o1.Pos {
				res.Pos++
			}
		case OpDel:
			if o2.Pos < o1.Pos {
				res.Pos--
			} else if o2.Pos == o1.Pos {
				return Operation{Type: OpNoop, ClientID: o1.ClientID}
			}
		}
	}

	return res
}

// Applies an operation to a UTF-8 rune slice document
func applyOp(doc *[]rune, op Operation) {
	switch op.Type {
	case OpIns:
		pos := op.Pos
		if pos < 0 {
			pos = 0
		}
		if pos > len(*doc) {
			pos = len(*doc)
		}
		*doc = append(*doc, 0)
		copy((*doc)[pos+1:], (*doc)[pos:])
		(*doc)[pos] = op.Char

	case OpDel:
		pos := op.Pos
		if pos >= 0 && pos < len(*doc) {
			*doc = append((*doc)[:pos], (*doc)[pos+1:]...)
		}

	case OpNoop:
		// Do nothing
	}
}

func runServer(
	n int,
	serverChan <-chan Message,
	clientChans []chan Message,
	serverAckChan <-chan Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	var serverDoc []rune

	for msg := range serverChan {
		switch msg.Kind {
		case "STOP":
			return

		case "OP_TO_SERVER":
			// Apply operation to central document
			applyOp(&serverDoc, msg.Op)

			// Broadcast to all other clients
			for peer := 0; peer < n; peer++ {
				if peer != msg.SenderID {
					clientChans[peer] <- Message{
						Kind:     "OP_FROM_SERVER",
						SenderID: msg.SenderID,
						Op:       msg.Op,
					}
				}
			}

			// Wait until all other clients transform and apply the broadcast operation
			for acks := 0; acks < n-1; acks++ {
				<-serverAckChan
			}

			// Confirm to the sending client that this operation was synced
			clientChans[msg.SenderID] <- Message{Kind: "ACK"}
		}
	}
}

func runClient(
	id int,
	inbox chan Message,
	serverChan chan<- Message,
	serverAckChan chan<- Message,
	mainReplyChan chan<- Message,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	var doc []rune
	var buffer []Operation

	for msg := range inbox {
		switch msg.Kind {
		case "STOP":
			return

		case "LOCAL_OP":
			// Step 1: Apply locally immediately and append to unsent buffer
			applyOp(&doc, msg.Op)
			buffer = append(buffer, msg.Op)
			mainReplyChan <- Message{Kind: "ACK"}

		case "READ":
			mainReplyChan <- Message{
				Kind: "READ_RES",
				Text: string(doc),
			}

		case "SYNC_CLIENT":
			// Step 2: Send buffered operations in order to server, then clear buffer
			for _, op := range buffer {
				serverChan <- Message{
					Kind:     "OP_TO_SERVER",
					SenderID: id,
					Op:       op,
				}
				// Wait for server broadcast completion before sending next op
				for ack := range inbox {
					if ack.Kind == "ACK" {
						break
					}
				}
			}
			buffer = nil
			mainReplyChan <- Message{Kind: "ACK"}

		case "OP_FROM_SERVER":
			// Step 3: Transform incoming operation against local buffer, and adapt buffer
			s := msg.Op
			newBuffer := make([]Operation, 0, len(buffer))
			for _, l := range buffer {
				newBuffer = append(newBuffer, IT(l, s))
				s = IT(s, l)
			}
			buffer = newBuffer
			applyOp(&doc, s)

			serverAckChan <- Message{Kind: "ACK", SenderID: id}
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

	clientChans := make([]chan Message, n)
	for i := 0; i < n; i++ {
		clientChans[i] = make(chan Message, n*2)
	}
	serverChan := make(chan Message, n*2)
	serverAckChan := make(chan Message, n*2)
	mainReplyChan := make(chan Message, 1)

	var wg sync.WaitGroup
	wg.Add(1)
	go runServer(n, serverChan, clientChans, serverAckChan, &wg)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go runClient(i, clientChans[i], serverChan, serverAckChan, mainReplyChan, &wg)
	}

	for opIdx := 1; opIdx <= m && opIdx < len(lines); opIdx++ {
		parts := strings.Fields(lines[opIdx])
		switch parts[0] {
		case "INS":
			id, _ := strconv.Atoi(parts[1])
			pos, _ := strconv.Atoi(parts[2])
			runes := []rune(parts[3])
			clientChans[id] <- Message{
				Kind: "LOCAL_OP",
				Op: Operation{
					Type:     OpIns,
					Pos:      pos,
					Char:     runes[0],
					ClientID: id,
				},
			}
			<-mainReplyChan

		case "DEL":
			id, _ := strconv.Atoi(parts[1])
			pos, _ := strconv.Atoi(parts[2])
			clientChans[id] <- Message{
				Kind: "LOCAL_OP",
				Op: Operation{
					Type:     OpDel,
					Pos:      pos,
					ClientID: id,
				},
			}
			<-mainReplyChan

		case "READ":
			id, _ := strconv.Atoi(parts[1])
			clientChans[id] <- Message{Kind: "READ"}
			reply := <-mainReplyChan
			fmt.Printf("\"%s\"\n", reply.Text)

		case "SYNC":
			// Synchronize clients sequentially in order 0, 1, ..., n-1
			for id := 0; id < n; id++ {
				clientChans[id] <- Message{Kind: "SYNC_CLIENT"}
				<-mainReplyChan
			}
		}
	}

	for i := 0; i < n; i++ {
		clientChans[i] <- Message{Kind: "STOP"}
	}
	serverChan <- Message{Kind: "STOP"}
	wg.Wait()
}
