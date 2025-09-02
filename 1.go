package main

import (
	"fmt"
)

// Função para calcular x^n
func power(x int, n int) int {
	result := 1
	for i := 0; i < n; i++ {
		result *= x
	}
	return result
}

func main() {
	var x, n int

	// Solicita ao usuário para digitar o valor de x e n
	fmt.Print("Digite o valor de x: ")
	fmt.Scan(&x)

	fmt.Print("Digite o valor de n (não-negativo): ")
	fmt.Scan(&n)

	// Verifica se n é negativo e exibe uma mensagem de erro se for
	if n < 0 {
		fmt.Println("O valor de n deve ser um inteiro não-negativo.")
		return
	}

	// Calcula x^n e imprime o resultado
	result := power(x, n)
	fmt.Printf("%d elevado a %d é %d\n", x, n, result)
}
