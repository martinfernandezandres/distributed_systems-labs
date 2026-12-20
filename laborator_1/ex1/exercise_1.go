package main

// importing packages (not using a package generates an error)
import "fmt"

func main() {
	// Al no inicializar 'n', Go le asigna automáticamente su "zero value" (0)
	var n int
	fmt.Print("Enter a natural number: ")
	// Pasamos '&n' (su dirección de memoria / puntero)
	fmt.Scan(&n)

	// Por definición matemática, un número primo tiene exactamente dos divisores positivos distintos (1 y él mismo). El 0, el 1 y los negativos no son primos.
	// Ventaja: Usar 'return' corta la ejecución en seco, evitando meter el resto del código dentro de un else innecesario.
	if n < 2 {
		fmt.Printf("%d is not a prime number.\n", n)
		return
	}

	// Partimos asumiendo que es primo (true) porque basta encontrar UN solo divisor para demostrar que no lo es.
	isPrime := true
	for i := 2; i < n; i += 1 {
		if n%i == 0 {
			isPrime = false
			// 'break' aborta el bucle al instante: una vez hallado un divisor, seguir buscando es perder tiempo.
			break
		}
	}

	if isPrime {
		fmt.Printf("%d is a prime number.\n", n)
	} else {
		fmt.Printf("%d is not a prime number.\n", n)
	}
}
