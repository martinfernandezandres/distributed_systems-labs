package main

import "fmt"

func main() {
	arr := [...]int{2, 7, 11, 8, 4, 9}
	fmt.Println("Array:", arr)

	var s int
	fmt.Print("Enter target sum s: ")
	fmt.Scan(&s)

	// Mapa que actúa como "memoria": guarda {número_visto : índice_donde_estaba}.
	seen := make(map[int]int)

	// i es el índice actual, num es el valor del array en esa posición.
	for i, num := range arr {
		// 1. Calculamos qué número nos falta para llegar a la suma 's'
		needed := s - num

		// 2. Buscamos en el mapa si ese número ya salió antes: Busca 'needed'. Si está, dime en qué posición estaba (oldIndex) y pon found a true
		oldIndex, found := seen[needed]

		// 3. Si estaba guardado, imprimimos su posición antigua y la actual
		if found {
			fmt.Println(oldIndex, i)
		}

		// 4. Apuntamos el número actual y su posición en el mapa para futuras vueltas
		seen[num] = i
	}
}
