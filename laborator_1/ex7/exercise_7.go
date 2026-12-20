package main

import (
	"bufio" // Importamos el paquete bufio para leer el archivo línea por línea
	"fmt"
	"os" // Importamos el paquete os para manejar archivos
)

func main() {
	file, err := os.Open("C:\\Users\\DELL\\OneDrive - Universidade da Coruña\\Escritorio\\Distributed Systems\\Laborator\\laborator_1\\ex7\\input.txt")

	// Verificamos si hubo un error al abrir el archivo. Si es así, imprimimos el error y salimos del programa.
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Usamos bufio.Scanner para leer el archivo palabra por palabra
	scanner := bufio.NewScanner(file)

	// Por defecto el escáner lee línea por línea. Con ScanWords le decimos que corte por palabras (espacios y saltos de línea).
	scanner.Split(bufio.ScanWords)

	var words []string

	// Leemos cada palabra del archivo y la agregamos al slice 'words'
	for scanner.Scan() {
		words = append(words, scanner.Text())
	}

	// Verificamos si hubo un error durante la lectura del archivo. Si es así, imprimimos el error y salimos del programa.
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Creamos un mapa para contar la frecuencia de cada palabra
	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}

	// Imprimir el resultado
	for word, count := range counts {
		fmt.Printf("%s: %d\n", word, count)
	}
}
