package main

import (
  "fmt"
)

// Função para converter Fahrenheit para Celsius
func fahrenheitToCelsius(fahrenheit float64) float64 {
  return (fahrenheit - 32) * 5 / 9
}

func main() {
  var fahrenheit float64

  // Solicita ao usuário para digitar a temperatura em Fahrenheit
  fmt.Print("Digite a temperatura em Fahrenheit: ")
  fmt.Scan(&fahrenheit)

  // Converte a temperatura para Celsius
  celsius := fahrenheitToCelsius(fahrenheit)

  // Exibe o resultado
  fmt.Printf("%.2f graus Fahrenheit é igual a %.2f graus Celsius.\n", fahrenheit, celsius)
}
