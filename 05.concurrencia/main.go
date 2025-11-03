package main

import (
	"fmt"
	"sync"
	"time"
)

// go —> goRutine
// GoRutine —> es un hilo de ejecucion ligero virtual
// Chanel —> comunicar informacion entre GoRutine

func sendHola(canal chan<- string) {
	time.Sleep(1 * time.Second)
	canal <- "Hola desde GoRutine"
}

func imprimirMensaje(canal <-chan string) {
	fmt.Println("Imprimiendo mensaje")
	mensaje := <-canal
	fmt.Println(mensaje)
}

func main() {
	canal := make(chan string)
	go sendHola(canal)
	imprimirMensaje(canal)

	canal2 := make(chan int)
	go func() {
		for i := 0; i < 5; i++ {
			canal2 <- i
		}
		close(canal2)
	}()

	// range sirve para leer  y el canal sirve para leer y escribir
	for i := range canal2 {
		fmt.Println(i)
	}

	// Ejemplo mutex
	var contador int
	var mu sync.RWMutex

	// Writer
	go func() {
		for i := 0; i < 5; i++ {
			mu.Lock()
			contador++
			mu.Unlock()
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// reader
	for i := 0; i < 3; i++ {
		go func(id int) {
			for j := 0; j < 5; j++ {
				mu.RLock()
				fmt.Printf("Leyendo desde la GoRutine %d: %d \n", id, contador)
				mu.RUnlock()
				time.Sleep(100 * time.Millisecond)
			}
		}(i)

	}
	time.Sleep(2 * time.Second)
}
