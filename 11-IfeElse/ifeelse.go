package main

import "fmt"

func main() {
	//Estruturas de controle são usadas para controlar o fluxo de execução do programa, permitindo que o programa tome decisões e repita blocos de código com base em condições específicas

	//Estrutura de controle if-else
	idade := 18
	if idade >= 18 {
		fmt.Println("Você é maior de idade")
	} else {
		fmt.Println("Você é menor de idade")
	}
//usando if init para declarar e inicializar uma variável dentro da estrutura de controle if
//essa variável só estará disponível dentro do bloco if
	if outraIdade:= idade; outraIdade == 18 {
		fmt.Println("Você tem exatamente 18 anos")
	} else {
		fmt.Println("Você não tem exatamente 18 anos")
	}
}