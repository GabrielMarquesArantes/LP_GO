package main

import (
  "bufio"
  "fmt"
  "os"
  "strings"
)

// Função para contar todas as ocorrências de uma palavra, incluindo sobreposições
func countOccurrences(text, word string) int {
  count := 0
  for i := 0; i <= len(text)-len(word); i++ {
    if text[i:i+len(word)] == word {
      count++
    }
  }
  return count
}

func main() {
  var frase, palavra string

  // Cria um scanner para ler a entrada do usuário
  scanner := bufio.NewScanner(os.Stdin)

  // Solicita ao usuário para digitar uma frase
  fmt.Print("Digite a frase: ")
  scanner.Scan()
  frase = scanner.Text()

  // Solicita ao usuário para digitar a palavra a ser contada
  fmt.Print("Digite a palavra a ser contada: ")
  scanner.Scan()
  palavra = scanner.Text()

  // Converte a frase e a palavra para maiúsculas para garantir uma comparação insensível a maiúsculas/minúsculas
  frase = strings.ToUpper(frase)
  palavra = strings.ToUpper(palavra)

  // Conta o número de vezes que a palavra ocorre na frase
  ocorrencias := countOccurrences(frase, palavra)

  // Exibe o resultado
  fmt.Printf("A palavra \"%s\" ocorre %d vez(es) na frase.\n", palavra, ocorrencias)
}
