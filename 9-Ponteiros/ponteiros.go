package main

import "fmt"

func main() {
	//declaração de ponteiro
	var variavel1 int = 10
	var variavel2 int = variavel1
	fmt.Println(variavel1, variavel2)

	//Ponteiro é uma referência de memória, então ao alterar a variável original, a variável2 também é alterada
	var variavel3 int = 10
	var ponteiro *int //guarda o endereço de memória de um inteiro

	//atribuindo o endereço de memória da variável3 para o ponteiro
	variavel3 = 10
	ponteiro = &variavel3

	fmt.Println(variavel3, *ponteiro) //* é o operador de desreferenciação, ou seja, ele acessa o valor armazenado no endereço de memória apontado pelo ponteiro

	//atribuindo um valor para a variável3
	variavel3 = 20
	fmt.Println(variavel3, ponteiro)

}
