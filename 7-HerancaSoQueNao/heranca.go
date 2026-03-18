package main

import "fmt"

type Animal struct {
	Nome string
}

type Cachorro struct {
	Animal
	Raca string
}

type Gato struct {
	Animal
	Cor string
}

func main() {
	cachorro := Cachorro{
		Animal: Animal{Nome: "Rex"},
		Raca:   "Labrador",	
	}
	gato := Gato{
		Animal: Animal{Nome: "Mia"},
		Cor:    "Preto",
	}

	fmt.Println("Cachorro:", cachorro.Nome, "-", cachorro.Raca)
	fmt.Println("Gato:", gato.Nome, "-", gato.Cor)
}