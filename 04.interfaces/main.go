package main

import (
	"fmt"
	"math"
)

// las interfaces no se implementan manualmente si no que se cumplen

type Forma interface {
	Area() float64
}

type Circulo struct {
	Radio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * c.Radio * c.Radio
}

func PrintArea(f Forma) {
	fmt.Println("El area es %.2f \n", f.Area())
}

func main() {
	c := Circulo{Radio: 10}
	PrintArea(c)
}
