package main

import (
  "fmt"
)

// Função para verificar se um número é primo
func isPrime(n int) bool {
  if n <= 1 {
    return false
  }
  if n <= 3 {
    return true
  }
  if n%2 == 0 || n%3 == 0 {
    return false
  }
  for i := 5; i*i <= n; i += 6 {
    if n%i == 0 || n%(i+2) == 0 {
      return false
    }
  }
  return true
}

func main() {
  var n int

  // Solicita ao usuário para digitar um número positivo
  fmt.Print("Digite um número inteiro positivo: ")
  fmt.Scan(&n)

  // Verifica se o número é primo e exibe o resultado
  if n < 1 {
    fmt.Println("O número deve ser um inteiro positivo.")
    return
  }

  if isPrime(n) {
    fmt.Printf("%d é um número primo.\n", n)
  } else {
    fmt.Printf("%d não é um número primo.\n", n)
  }
}
