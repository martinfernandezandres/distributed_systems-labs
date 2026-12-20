package main

import "fmt"

func main() {
	// Declaración e inicialización de un MAP (diccionario): clave 'string' (nombre) -> valor 'int' (altura).
	// NOTA: En Go, un map no mantiene un orden específico de los elementos, por lo que si queremos imprimirlos en un orden determinado, necesitamos crear un slice de claves y ordenarlo.
	people := map[string]int{
		"Andrei": 190,
		"Maria":  165,
		"Ion":    182,
		"Elena":  172,
		"George": 178,
		"Ana":    165,
	}

	// Creamos un slice de nombres para poder ordenarlos según la altura.
	// Sintaxis de make: make([]T, length, capacity) -> crea un slice de tipo T con longitud 'length' y capacidad 'capacity'.
	names := make([]string, 0, len(people))

	// Al iterar sobre un map, obtenemos pares clave-valor. En este caso, solo necesitamos las claves (nombres), por lo que usamos 'range' para iterar sobre el map y extraer los nombres. Si quisiéramos los valores, podríamos usar 'for name, height := range people'
	for name := range people {
		names = append(names, name)
	}

	// Bucle exterior: Recorre cada elemento del slice 'names' hasta el penúltimo elemento (len(names)-1) porque en cada iteración del bucle interior, comparamos el elemento actual con el siguiente.
	for i := 0; i < len(names)-1; i++ {

		// Bucle interior: Compara cada elemento con el siguiente, hasta el penúltimo elemento menos 'i' (porque los últimos 'i' elementos ya están ordenados).
		for j := 0; j < len(names)-i-1; j++ {

			// Si la persona actual es más baja que la siguiente, las intercambiamos
			if people[names[j]] < people[names[j+1]] {
				names[j], names[j+1] = names[j+1], names[j]
			}
		}
	}

	fmt.Println("People sorted by height (descending):")
	for _, name := range names {
		fmt.Printf("%s (%d cm)\n", name, people[name])
	}
}
