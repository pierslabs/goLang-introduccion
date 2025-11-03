package main

import (
	"errors"
	"fmt"
)

func sum(a, b int) int {
	return a + b
}

func division(a, b float64) (float64, float64, error) {

	if b == 0 {
		return 0, 0, errors.New("No se puede dividir entre 0")
	}
	cociente := a / b
	resto := float64(int(a) % int(b))
	return cociente, resto, nil
}

// multiple args
func printNames(names ...string) {
	for _, name := range names {
		fmt.Println(name)
	}
}

// closure
func closure() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

type Rectangle struct {
	Width, Height int
}

func (r Rectangle) Area() int {
	return r.Width * r.Height
}

// Punteros
// * —> puntero
// & —> referencia | direccion de memoriax

// referencia de nombre a que apunta a un espacio de memoria que contiene el valor 1

// puntero a un espacio de memoria que contiene el valor 1
func incrementaPuntero(numero *int) {
	// nunca modifiques el argumento directamente haz una copia
	*numero++
}

// numero es una copia del valor de a
func incrementa(numero int) {
	numero++
}

// por que utilizar punteros
// modificar elemento original : mala practica |-> efectos secundario
/*
	imagina tener un array de 1000 elementos por cada metodo estaria copiando y copiando y copiando
	lo suyo es pasarlo como viene y hacer lo que tenga que hacer
*/

func main() {

	cociente, resto, errorDivision := division(10, 0)
	if errorDivision != nil {
		fmt.Println(errorDivision)
	}

	fmt.Println(cociente, resto)

	cont := closure()
	fmt.Println("contador", cont())
	fmt.Println("contador", cont())

	printNames("Juan", "Pedro", "Maria")

	area := Rectangle{Width: 10, Height: 20}
	fmt.Println(area.Area())

	valor := 10

	// Punteros
	fmt.Println(valor)
	incrementa(valor)
	fmt.Println(valor)
	incrementaPuntero(&valor)
	fmt.Println(valor)

	puntero := new(int) // puntero a un espacio de memoria que contiene el valor 0
	fmt.Println(puntero)
	fmt.Println(*puntero)
}
