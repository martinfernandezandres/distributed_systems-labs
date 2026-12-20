package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	var n, k int
	fmt.Print("Enter n (nodes) and k (iterations): ")
	fmt.Scan(&n, &k)

	if n <= 0 || k < 0 {
		fmt.Println("Invalid input: n must be > 0 and k must be >= 0.")
		return
	}

	// Valores iniciales de los n nodos
	x := make([]float64, n)
	fmt.Printf("Enter %d initial real values separated by spaces: ", n)
	for i := 0; i < n; i++ {
		fmt.Scan(&x[i])
	}

	// Solo iteramos si hay al menos 2 nodos para formar pareja
	if n >= 2 {
		for step := 0; step < k; step++ {
			// Como el formato de entrada no incluye aristas, se asume grafo completo:
			// elegimos dos nodos distintos (i, j) al azar
			i := rand.Intn(n)
			j := rand.Intn(n)
			for j == i {
				j = rand.Intn(n)
			}

			// Intercambio Push-Pull: ambos nodos adoptan la media de sus valores
			avg := (x[i] + x[j]) / 2.0
			x[i] = avg
			x[j] = avg
		}
	}

	// Comprobación de convergencia con tolerancia (evita falsos negativos por redondeo en float64)
	const epsilon = 1e-6
	converged := true
	for i := 1; i < n; i++ {
		if math.Abs(x[i]-x[0]) > epsilon {
			converged = false
			break
		}
	}

	if converged {
		fmt.Printf("All nodes converged to: %.4f\n", x[0])
	} else {
		fmt.Print("Not converged. Final values: ")
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", x[i])
		}
		fmt.Println()
	}
}
