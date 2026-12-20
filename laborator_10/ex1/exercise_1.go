package main

import (
	"fmt"
	"math/rand"
)

// Mensaje que viaja por chan Message entre nodos
type Message struct {
	From int
	Data string
}

// Cada nodo corre en su propia goroutine
func node(
	id int,
	neighbors []int,
	initiallyInfected bool,
	inboxes []chan Message,
	cmdCh chan string,
	sentDone chan int,
	stateDone chan bool,
) {
	infected := initiallyInfected

	// Espera órdenes de main() hasta que cierre cmdCh
	for cmd := range cmdCh {
		if cmd == "SEND" {
			// FASE 1: Solo los nodos que ya eran I al inicio de la ronda envían Push
			sent := 0
			if infected && len(neighbors) > 0 {
				target := neighbors[rand.Intn(len(neighbors))]
				inboxes[target] <- Message{From: id, Data: "INFECT"}
				sent = 1
			}
			sentDone <- sent
		} else if cmd == "UPDATE" {
			// FASE 2: Leemos todos los mensajes recibidos en esta ronda.
			// Como nadie está enviando en esta fase, es seguro usar len(inboxes[id]).
			for len(inboxes[id]) > 0 {
				<-inboxes[id]
				infected = true
			}
			stateDone <- infected
		}
	}
}

func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)

	// Lista de adyacencia del grafo no dirigido
	graph := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	// Buzones con búfer de tamaño n: en una ronda, como máximo n nodos
	// pueden enviar a un mismo destino, así nunca se bloquea el envío (sin deadlock).
	inboxes := make([]chan Message, n)
	cmdChs := make([]chan string, n)
	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message, n)
		cmdChs[i] = make(chan string)
	}

	sentDone := make(chan int, n)
	stateDone := make(chan bool, n)

	// Arrancamos una goroutine por cada nodo
	for i := 0; i < n; i++ {
		go node(i, graph[i], i == s, inboxes, cmdChs[i], sentDone, stateDone)
	}

	rounds := 0
	totalMessages := 0
	infectedCount := 1 // Al inicio solo el nodo s está infectado

	for infectedCount < n {
		rounds++

		// FASE 1: Envío (Push)
		for i := 0; i < n; i++ {
			cmdChs[i] <- "SEND"
		}
		for i := 0; i < n; i++ {
			totalMessages += <-sentDone
		}

		// FASE 2: Recepción y actualización
		for i := 0; i < n; i++ {
			cmdChs[i] <- "UPDATE"
		}
		infectedCount = 0
		for i := 0; i < n; i++ {
			if <-stateDone {
				infectedCount++
			}
		}
	}

	// Cerramos canales de control para finalizar las goroutines limpiamente
	for i := 0; i < n; i++ {
		close(cmdChs[i])
	}

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}
