package main

import "fmt"

// Mensaje que intercambia cada nodo con sus vecinos en cada ronda
type Message struct {
	From     int
	Estimate []float64
}

func node(
	id int,
	a []float64,
	b float64,
	neighbors []int,
	degrees []int,
	inboxes []chan Message,
	cmdCh chan string,
	doneCh chan bool,
	resultsCh chan Message,
) {
	n := len(a)

	// Estimación inicial xi(0) = 0 (Go inicializa float64 a 0.0)
	x := make([]float64, n)

	// 1. Calculamos los pesos locales (matriz doblemente estocástica)
	weights := make(map[int]float64)
	sumWeights := 0.0
	myDegree := len(neighbors)
	for _, nb := range neighbors {
		maxDeg := myDegree
		if degrees[nb] > maxDeg {
			maxDeg = degrees[nb]
		}
		w := 1.0 / float64(1+maxDeg)
		weights[nb] = w
		sumWeights += w
	}
	wSelf := 1.0 - sumWeights

	// Norma al cuadrado ||ai||^2 (constante para este nodo)
	normSq := 0.0
	for k := 0; k < n; k++ {
		normSq += a[k] * a[k]
	}

	// Bucle síncrono controlado por main() en dos fases: SEND y UPDATE
	for cmd := range cmdCh {
		if cmd == "SEND" {
			// FASE 1: Enviar la estimación actual xi(t) a todos los vecinos
			for _, nb := range neighbors {
				inboxes[nb] <- Message{From: id, Estimate: x}
			}
			doneCh <- true

		} else if cmd == "UPDATE" {
			// FASE 2a: Consenso (media ponderada).
			// Creamos un slice nuevo 'z' en vez de modificar 'x' para evitar
			// data races con los vecinos que acaban de leer 'x' en la ronda t.
			z := make([]float64, n)
			for k := 0; k < n; k++ {
				z[k] = wSelf * x[k]
			}

			for i := 0; i < len(neighbors); i++ {
				msg := <-inboxes[id]
				w := weights[msg.From]
				for k := 0; k < n; k++ {
					z[k] += w * msg.Estimate[k]
				}
			}

			// FASE 2b: Proyección ortogonal sobre el hiperplano Hi
			// Comprobamos normSq > 1e-12 para evitar división por cero si a = 0
			if normSq > 1e-12 {
				dot := 0.0
				for k := 0; k < n; k++ {
					dot += a[k] * z[k]
				}
				factor := (dot - b) / normSq
				for k := 0; k < n; k++ {
					z[k] -= factor * a[k]
				}
			}

			x = z
			doneCh <- true
		}
	}

	// Al cerrar cmdCh, el nodo envía su estimación final xi(T) a main()
	resultsCh <- Message{From: id, Estimate: x}
}

func main() {
	var m, n, e, T int
	fmt.Scan(&m, &n, &e, &T)

	// Leemos las m ecuaciones: coeficientes a[i] y término independiente b[i]
	a := make([][]float64, m)
	b := make([]float64, m)
	for i := 0; i < m; i++ {
		a[i] = make([]float64, n)
		for k := 0; k < n; k++ {
			fmt.Scan(&a[i][k])
		}
		fmt.Scan(&b[i])
	}

	// Leemos las e aristas no dirigidas
	graph := make([][]int, m)
	for i := 0; i < e; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	// Grado de cada nodo (para que cada uno calcule sus pesos locales)
	degrees := make([]int, m)
	for i := 0; i < m; i++ {
		degrees[i] = len(graph[i])
	}

	// Buzones con búfer igual al grado de cada nodo: en cada ronda recibe
	// exactamente 1 mensaje por vecino, así nunca se bloquea el envío (sin deadlock).
	inboxes := make([]chan Message, m)
	cmdChs := make([]chan string, m)
	for i := 0; i < m; i++ {
		inboxes[i] = make(chan Message, degrees[i])
		cmdChs[i] = make(chan string)
	}

	doneCh := make(chan bool, m)
	resultsCh := make(chan Message, m)

	// Lanzamos una goroutine por cada nodo
	for i := 0; i < m; i++ {
		go node(i, a[i], b[i], graph[i], degrees, inboxes, cmdChs[i], doneCh, resultsCh)
	}

	// Ejecutamos las T rondas síncronas
	for t := 0; t < T; t++ {
		// Fase 1: todos envían
		for i := 0; i < m; i++ {
			cmdChs[i] <- "SEND"
		}
		for i := 0; i < m; i++ {
			<-doneCh
		}

		// Fase 2: todos promedian y proyectan
		for i := 0; i < m; i++ {
			cmdChs[i] <- "UPDATE"
		}
		for i := 0; i < m; i++ {
			<-doneCh
		}
	}

	// Finalizamos las goroutines y recogemos resultados
	for i := 0; i < m; i++ {
		close(cmdChs[i])
	}

	finalEstimates := make([][]float64, m)
	for i := 0; i < m; i++ {
		msg := <-resultsCh
		finalEstimates[msg.From] = msg.Estimate
	}

	// Imprimimos xi(T) en orden 0..m-1 con 4 decimales
	for i := 0; i < m; i++ {
		for k := 0; k < n; k++ {
			if k > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", finalEstimates[i][k])
		}
		fmt.Println()
	}
}
