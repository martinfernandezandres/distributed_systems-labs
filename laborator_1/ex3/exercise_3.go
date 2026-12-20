package main

import "fmt"

func main() {

	// Se declara un slice de enteros con los números dados
	numbers := []int{10, 15, 22, 33, 40, 51, 68}

	// Creamos un slice vacío para almacenar los números pares
	var evenNumbers []int

	// Se usa _ para ignorar el índice, ya que no es necesario en este caso
	// num representa cada elemento del slice 'numbers'
	for _, num := range numbers {
		if num%2 == 0 {
			evenNumbers = append(evenNumbers, num)
		}
	}

	fmt.Println("Original sequence:", numbers)
	fmt.Println("Even numbers slice:", evenNumbers)
}
