package main

import "fmt"

func main() {
	//Map é uma coleção de pares chave-valor, onde cada chave é única e é usada para acessar o valor correspondente
	//Map é um tipo de dado composto, ou seja, ele pode armazenar vários valores do mesmo tipo
	//Map é um tipo de dado dinâmico, ou seja, ele pode crescer ou diminuir de tamanho conforme necessário

	usuario := map[string]string{
		"nome":      "Brian",
		"sobrenome": "Greene",
	}
	fmt.Println(usuario)

	//Aninhando mapas
	usuarios := map[string]map[string]string{
		"usuario1": {
			"nome":      "Brian",
			"sobrenome": "Greene",
		},
		"usuario2": {
			"nome":      "Alice",
			"sobrenome": "Smith",
		},
	}
	fmt.Println(usuarios)
	//Deletando um elemento do mapa
	delete(usuarios, "usuario1")
	fmt.Println(usuarios)

	//Verificando se uma chave existe no mapa
	_, existe := usuarios["usuario1"]
	fmt.Println("Usuario1 existe?", existe)

	//Iterando sobre um mapa
	for chave, valor := range usuarios {
		fmt.Println("Chave:", chave, "Valor:", valor)
	}

	//Mapas são mutáveis, ou seja, podemos alterar os valores associados às chaves
	usuarios["usuario2"]["sobrenome"] = "Johnson"
	fmt.Println(usuarios)

	//Mapas são não ordenados, ou seja, a ordem dos elementos pode variar a cada execução do programa
	//Mapas são implementados como tabelas de hash, o que significa que a busca por um valor associado a uma chave é muito rápida, mesmo para grandes conjuntos de dados
	//Mapas são usados para armazenar dados que precisam ser acessados rapidamente por meio de chaves, como informações de usuários, configurações, etc.
}
