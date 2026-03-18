package main

import (
	"fmt"
	"reflect"
)

func main() {
	var array [5]int
	fmt.Println("Array:", array)

	var array1 [5]string
	array1[0] = "Posição 1"
	fmt.Println(array1)

	array2 :=[5]string{"A", "B", "C", "D", "E"}
	fmt.Println(array2)

	array3 := [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(array3)

	//Slices
	slice := []int{1, 2, 3, 4, 5}
	fmt.Println("Slice:", slice)

	fmt.Println(reflect.TypeOf(slice))
	fmt.Println(reflect.TypeOf(array))

	//append retorna um novo slice com o elemento adicionado
	slice = append(slice, 6)
	fmt.Println("Slice após append:", slice)
//SLICE É UMA VISÃO DE UM ARRAY, ENTÃO SE ALTERAR O ARRAY, O SLICE TAMBÉM VAI SER ALTERADO
//FUNCIONA AO CONTRÁRIO TAMBÉM, SE ALTERAR O SLICE, O ARRAY TAMBÉM VAI SER ALTERADO
//COMO SE FOSSE UM PONTEIRO PARA O ARRAY
	slice2 := array2[1:3]
	fmt.Println("Slice2:", slice2)

	array2[1] = "Posição alterada"
	fmt.Println("Array2 após alteração:", array2)

	//Arrays internos
	slice3 := make([]float32, 10, 15) //make cria um slice com o tipo float32, com tamanho 10 e capacidade 15
	fmt.Println("Slice3:", slice3)
	fmt.Println("Tamanho do Slice3:", len(slice3))
	fmt.Println("Capacidade do Slice3:", cap(slice3))

	slice3 = append(slice3, 5) //append retorna um novo slice com o elemento adicionado, como a capacidade do slice3 é 15, ele não precisa criar um novo array interno, então ele apenas adiciona o elemento no array interno existente
	fmt.Println("Slice3 após append:", slice3)
	slice3 = append(slice3, 6)
	fmt.Println("Slice3 após segundo append:", slice3)
}