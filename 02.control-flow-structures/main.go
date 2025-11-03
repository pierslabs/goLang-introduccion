package main

import "fmt"

func main() {
	// defer es una funcion que se ejecuta al finalizar la funcion
	defer fmt.Println("Hola")

	edad := 20
	if edad < 18 {
		fmt.Println("You are old enough to vote")
		return
	}

	fmt.Println("You are not old enough to vote")

	for i := 0; i < 10; i++ {
		fmt.Printf("Iteration: %d \n", i)
	}

	n := 0
	for n < 3 {
		fmt.Printf("n: %d \n", n)
		n++
	}

	for {
		n++
		if n == 5 {
			continue
		}

		fmt.Println("Bucle infinito", n)
		if n >= 7 {
			fmt.Println("n >= 7: ", n)
			break
		}
	}

	slice := []int{1, 2, 3, 4, 5}

	for index, value := range slice {
		fmt.Printf("Index: %d, Value: %d \n", index, value)
	}

	valueOfExpr := 10
	switch valueOfExpr {
	case 1:
		fmt.Println("case 1")
	case 2:
		fmt.Println("case 2")
	default:
		fmt.Println("default")
		break

	}

}
