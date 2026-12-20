package main

import "fmt"

func main() {
	// Cualquier literal decimal (1.5) es float64 por defecto, por eso hace falta indicar []float32 explícitamente si queremos precisión simple.
	values := []float32{1.5, 2.75, 3.0, 4.25, 5.5}
	fmt.Println("Initial slice:", values)

	var index int
	fmt.Print("Enter index to remove: ")
	fmt.Scan(&index)

	// Verificamos que el índice esté dentro de los límites del slice (ultimo índice válido = len(values) - 1)
	if index < 0 || index >= len(values) {
		fmt.Println("Error: index out of bounds.")
		return
	}

	// Values se forma de la concatenación de dos sub-slices: el que va desde el inicio hasta el índice (excluyendo el índice) y el que va desde el índice + 1 hasta el final.
	values = append(values[:index], values[index+1:]...)
	fmt.Println("Updated slice:", values)
}
