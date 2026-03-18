package main

import "fmt"

type Pessoa struct {
	Nome  string
	Idade int
	Endereco Endereco
}

type Endereco struct {
	Rua   string
	Cidade string
}
//formas de criar uma struct
func main() {
	pessoa := Pessoa{
		Nome:  "João",
		Idade: 30,
		Endereco: Endereco{
			Rua:   "Rua das Flores",
			Cidade: "São Paulo",
		},
	}
	fmt.Println("Pessoa:", pessoa)
//----------------------------------------
	var u Pessoa
	u.Nome = "Maria"
	u.Idade = 25
	fmt.Println("Usuário:", u)
//----------------------------------------
	pessoa2 := Pessoa{"Carlos", 40, Endereco {"Avenida Central", "Rio de Janeiro"}}
	fmt.Println("Pessoa 2:", pessoa2)
}