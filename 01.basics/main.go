package main

import (
	"fmt"
	"strings"
)

var entero int = 10

func main() {
	entero2 := 10
	decimal := 10.23
	suma := entero2 + int(decimal)

	//textos
	mensaje := "Hola mundo"
	concaTenado := mensaje + " " + "soy un texto"
	enMayusculas := strings.ToUpper(mensaje)

	// Boleanos
	esVerdadero := true

	// Array y Slice
	arrayFijo := [3]int{1, 2, 3}
	sliceVariableDinamico := []int{1, 2, 3}
	sliceVariableDinamico = append(sliceVariableDinamico, 4)
	longitud := len(sliceVariableDinamico)
	// capacidad que tiene el slice
	capacidad := cap(sliceVariableDinamico)

	// Mapas - diccionario
	diccionario := map[string]int{
		"hola":  1,
		"mundo": 2,
	}
	// diccionario[key]
	// diccionario["hola"]
	// diccionario["mundo"]
	// diccionario["adios"] = 3
	// delete(diccionario, "adios")

	// Structs —> importante poner Mayusculas hace que se pueda importar si los nombres de las props o del mismo struct estam en minusculas
	//  pertenecen exclusivamente a ese archivo si están en mayusculas se pueden import es como un export en JS/TS
	type persona struct {
		Nombre string
		Edad   int
	}
	persona1 := persona{
		Nombre: "Juan",
		Edad:   20,
	}
	persona2 := persona{
		Nombre: "Pedro",
	}

	// Imprimir en consola
	fmt.Println(entero)
	fmt.Println(suma)
	fmt.Println(concaTenado)
	fmt.Println(enMayusculas)
	fmt.Println(esVerdadero)
	fmt.Println(arrayFijo)
	fmt.Println(sliceVariableDinamico)
	fmt.Println(longitud)
	fmt.Println(capacidad)
	fmt.Println(diccionario)
	fmt.Println(persona1)
	fmt.Println(persona2)
}

// bool —> true false | flag o condición
// string —> cadena de caracteres | represantacion de texto
// int int8 int16 int32 int64 —> entero | controlar tamaño de los enteros
// uin uin8 16 uin32 uin64 —> entero sin signo | no es negativo hasta 255
// float32 float64 —> representar valores numericos reales numeros con puntos —> 32 | 64 depende sistema si es de 32 bits o 64 bits
// byte —> uint8  trabajar con datos binarios
// rune -> int32 cuando queremos representar  un solo caracter que ocupa mas de un byte ❤️ <200>
// complex64 complex128 -> cuando tiene parte real y parte imaginaria  N + iN
