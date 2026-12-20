package main

import "fmt"

func main() {
	// Declaración de un ARRAY estático: los tres puntos '[...]' le dicen al compilador que cuente los elementos y fije su tamaño automáticamente (equivale a [6]int).
	arr := [...]int{42, 15, 8, 99, 23, 4}
	fmt.Println("Original array:", arr)

	n := len(arr)

	// BUCLE EXTERNO (pasadas): Solo hacen falta 'n - 1' pasadas (si colocas los 5 mayores al final, el 6º ya queda ordenado al principio)
	for i := 0; i < n-1; i += 1 {

		// BUCLE INTERNO (comparaciones adyacentes):
		// · El '- 1' evita salirnos del array al mirar 'arr[j+1]'.
		// · El '- i' evita volver a comprobar los últimos 'i' elementos, que ya están ordenados al final.
		for j := 0; j < n-i-1; j++ {

			// Si el elemento actual es mayor que el siguiente, están desordenados y los intercambiamos (swap)
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	fmt.Println("Sorted array:", arr)
}
