package main

import (
	"errors"
	"fmt"
)

func main() {
	//numeros inteiros
	var inteiro int16 = -100
	fmt.Println(inteiro)

	var numero2 uint8 = 255
	fmt.Println(numero2)

	var numero3 rune = 12345
	fmt.Println(numero3)

	var numero4 byte = 255
	fmt.Println(numero4)

	//numeros reais
	var numero5 float32 = 3.14
	fmt.Println(numero5)

	numeroReal2 := 2.71828
	fmt.Println(numeroReal2)

	//strings obs: Não existe char em Go, apenas string
	var texto string = "Olá, mundo!"
	fmt.Println(texto)

	char := 'B'
	fmt.Printf("%c\n", char)

	//booleanos
	var booleano bool = true
	fmt.Println(booleano)

	//tipo erro
	var erro error = errors.New("Ocorreu um erro")
	fmt.Println(erro)
}