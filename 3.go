package main

import (
  "fmt"
)

func main() {
  var n int

  // Solicita ao usuário para digitar um número inteiro positivo
  fmt.Print("Digite um número inteiro positivo: ")
  fmt.Scan(&n)

  // Verifica se o número é positivo
  if n <= 0 {
    fmt.Println("O número deve ser um inteiro positivo.")
    return
  }

  // Inicializa o primeiro número ímpar
  odd := 1

  // Imprime os n primeiros números naturais ímpares
  for i := 0; i < n; i++ {
    fmt.Println(odd)
    odd += 2 // Passa para o próximo número ímpar
  }
}
