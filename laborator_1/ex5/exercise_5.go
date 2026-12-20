package main

import "fmt"

func main() {
	// Se declara un slice de strings con las palabras dadas, ya que nuestro objetivo es invertir el orden de las palabras en la frase, no invertir las palabras en sí mismas.
	slice := []string{"Laboratorul", "de", "sisteme", "distribuite"}
	fmt.Println("Original:", slice)

	left := 0               // Empieza al principio
	right := len(slice) - 1 // Empieza al final

	for left < right {
		// 1. Intercambia los extremos
		slice[left], slice[right] = slice[right], slice[left]

		// 2. Acerca ambos índices hacia el centro
		left++
		right--
	}
	fmt.Println("Reversed:", slice)
}
