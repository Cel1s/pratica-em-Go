package main

import (
	"fmt"
)

func main() {
	// for loop
	// i := 0

	// for i < 10 {
	// 	i++
	// 	fmt.Println("incrementando i")
	// 	time.Sleep(time.Second)
	// }

	// fmt.Println(i)
	// for loop with initializer, condition and post statement
	// for j := 0; j < 10; j +=2 {
	// 	fmt.Println("incrementando j", j)
	// 	time.Sleep(time.Second)
	// }

	nomes := [3]string{"Alice", "Bob", "Charlie"}
	for indice, nome := range nomes {
		fmt.Println("Olá, ", indice, nome)
	}
	//range com string, retorna o índice e o valor da letra baseado na tabela ascii
	//se quiser o valor da letra, basta converter para string
	for indice, letra := range "GoLang" {
		fmt.Println("Índice: ", indice, "Letra: ", string(letra))
	}

	//range com map, retorna a chave e o valor
	idades := map[string]int{
		"Alice":   30,
		"Bob":     25,
		"Charlie": 35,
	}
	for nome, idade := range idades {
		fmt.Println("Nome: ", nome, "Idade: ", idade)
	}

	//range com slice, retorna o índice e o valor
	cores := []string{"vermelho", "verde", "azul"}
	for indice, cor := range cores {
		fmt.Println("Índice: ", indice, "Cor: ", cor)
	}

	//range com array, retorna o índice e o valor
	numeros := [5]int{1, 2, 3, 4, 5}
	for indice, numero := range numeros {
		fmt.Println("Índice: ", indice, "Número: ", numero)
	}

	//range com canal, retorna o valor recebido do canal
	canal := make(chan string)
	go func() {
		canal <- "Olá"
		canal <- "Mundo"
		close(canal)
	}()
	for mensagem := range canal {
		fmt.Println("Mensagem recebida: ", mensagem)
	}
	//range com struct, retorna o índice e o valor
	type Pessoa struct {
		Nome  string
		Idade int
	}

	pessoas := []Pessoa{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
	}
	for indice, pessoa := range pessoas {
		fmt.Println("Índice: ", indice, "Pessoa: ", pessoa.Nome, "Idade: ", pessoa.Idade)
	}

	//for infinito
	// for {
	// 	fmt.Println("Loop infinito")
	// 	time.Sleep(time.Second)
	// }
}
