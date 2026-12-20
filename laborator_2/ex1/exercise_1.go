package main

import "fmt"

func main() {

	// 1. CREACIÓN DEL CANAL (SIN BÚFER)
	// Usamos 'make' porque un canal sin inicializar vale 'nil' y bloquearía el programa.
	// Al no poner capacidad (ej. make(chan string, 1)), es un canal SIN BÚFER (unbuffered)
	ch := make(chan string)

	// 2. GOROUTINE SECUNDARIA (CONCURRENCIA)
	// 'go' lanza esta función en un hilo ligero independiente mientras main() sigue ejecutándose.
	go func() {
		// La flecha '<-' indica que el dato ENTRA en el canal (envío).
		// Esta goroutine se queda pausada (bloqueada) aquí hasta que main() lea el mensaje.
		ch <- "salut"
	}()

	// 3. RECEPCIÓN Y SINCRONIZACIÓN EN MAIN
	// La flecha '<-' sale del canal hacia la variable 'msg' (lectura)
	msg := <-ch

	// Una vez ambos extremos se han encontrado y pasado el dato, main() continúa e imprime.
	fmt.Println("Received in main:", msg)
}
