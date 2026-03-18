package main

// função de soma
func somar(n1 int8, n2 int8) int8 {
	return n1 + n2
}

func main() {
	soma := somar(10, 20)
	println("A soma é:", soma)

	//variável do tipo função
	var f = func(txt string) string {
		println(txt)
		return txt
	}
	resultado := f("Texto da função anônima")
	println("Resultado da função anônima:", resultado)
	
	//função retornando mais de um valor
	resultadosSoma, resultadoSubtracao := calculosMatematicos(15, 5)
	println("Resultado da soma:", resultadosSoma)
	println("Resultado da subtração:", resultadoSubtracao)

	//função que retorna mais de um valor, mas ignorando um deles
	resultadosSoma, _ = calculosMatematicos(15, 5)
	println("Resultado da soma:", resultadosSoma)
}

//função retornando mais de um valor
func calculosMatematicos(n1, n2 int8) (int8, int8) {
	soma := n1 + n2
	subtracao := n1 - n2
	return soma, subtracao
}
