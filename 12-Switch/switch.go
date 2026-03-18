package main

import "fmt"

func diaDaSemana(numero int) string {
	switch numero {
	case 1:
		return "Domingo"
		fallthrough //O fallthrough é usado para continuar a execução do próximo case, mesmo que a condição do case atual seja verdadeira. Ele é útil quando queremos executar o mesmo bloco de código para vários casos.
	case 2:
		return "Segunda-feira"
	case 3:
		return "Terça-feira"
	case 4:
		return "Quarta-feira"
	case 5:
		return "Quinta-feira"
	case 6:
		return "Sexta-feira"
	case 7:
		return "Sábado"
	default:
		return "Dia inválido"

	}
}

func diaDaSemana2(numero int) string {
	switch {
	case numero == 1:
		return "Domingo"
	case numero == 2:
		return "Segunda-feira"
	case numero == 3:
		return "Terça-feira"
	case numero == 4:
		return "Quarta-feira"
	case numero == 5:
		return "Quinta-feira"
	case numero == 6:
		return "Sexta-feira"
	case numero == 7:
		return "Sábado"
	default:
		return "Dia inválido"
	}
}

func main() {
	fmt.Println("Switch")

	dia := diaDaSemana(200)
	fmt.Println("O dia da semana é:", dia)

	dia2 := diaDaSemana2(200)
	fmt.Println("O dia da semana é:", dia2)
}
