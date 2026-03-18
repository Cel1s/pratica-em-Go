package main

import "fmt"

func main() {
	//operadores aritméticos
	soma := 10 + 5
	subtracao := 10 - 5
	multiplicacao := 10 * 5
	divisao := 10 / 5
	resto := 10 % 3
	println("Soma:", soma)
	println("Subtração:", subtracao)
	println("Multiplicação:", multiplicacao)
	println("Divisão:", divisao)
	println("Resto:", resto)

	//Atribuição
	var variavel string = "String"
	variavel2 := "Outra string"
	fmt.Println(variavel, variavel2)

	//Operadores relacionais
	fmt.Println("10 é igual a 5?", 10 == 5)
	fmt.Println("10 é diferente de 5?", 10 != 5)
	fmt.Println("10 é maior que 5?", 10 > 5)
	fmt.Println("10 é menor que 5?", 10 < 5)
	fmt.Println("10 é maior ou igual a 5?", 10 >= 5)
	fmt.Println("10 é menor ou igual a 5?", 10 <= 5)

	//Operadores lógicos
	fmt.Println("Verdadeiro E Verdadeiro?", true && true) //warning: redundancia
	fmt.Println("Verdadeiro E Falso?", true && false)
	fmt.Println("Verdadeiro OU Falso?", true || false)
	fmt.Println("Falso OU Falso?", false || false)
	fmt.Println("Não Verdadeiro?", !true)
	fmt.Println("Não Falso?", !false)

	//Operadores unários
	numero := 10
	numero++
	fmt.Println("Número após incremento:", numero)
	numero--
	fmt.Println("Número após decremento:", numero)
	numero += 5
	fmt.Println("Número após adição:", numero)
	numero -= 3
	fmt.Println("Número após subtração:", numero)
	numero *= 2
	fmt.Println("Número após multiplicação:", numero)
	numero /= 4
	fmt.Println("Número após divisão:", numero)
	numero %= 3
	fmt.Println("Número após resto:", numero)

	//Operadores ternários (Go não possui operador ternário, mas podemos usar if-else)
	idade := 18
	var resultado string
	if idade >= 18 {
		resultado = "Maior de idade"
	} else {
		resultado = "Menor de idade"
	}
	fmt.Println("Resultado:", resultado)
}