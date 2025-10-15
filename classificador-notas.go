package main

import (
	"fmt"
	"strconv"
	"strings"
)

func lerLinha() string {
	var linha string
	fmt.Scanln(&linha)
	return linha
}

func main() {
	var nome string
	var nota1, nota2, nota3 float64

	fmt.Print("Nome do aluno: ")
	nome = lerLinha()

	fmt.Print("Nota 1: ")
	entrada1 := lerLinha()
	nota1, _ = strconv.ParseFloat(strings.TrimSpace(entrada1), 64)

	fmt.Print("Nota 2: ")
	entrada2 := lerLinha()
	nota2, _ = strconv.ParseFloat(strings.TrimSpace(entrada2), 64)

	fmt.Print("Nota 3: ")
	entrada3 := lerLinha()
	nota3, _ = strconv.ParseFloat(strings.TrimSpace(entrada3), 64)

	media := (nota1 + nota2 + nota3) / 3

	var classificacao string
	var emoji string

	if media >= 9.0 && media <= 10.0 {
		classificacao = "A (Excelente)"
		emoji = "🌟"
	} else if media >= 8.0 && media < 9.0 {
		classificacao = "B (Ótimo)"
		emoji = "👏"
	} else if media >= 7.0 && media < 8.0 {
		classificacao = "C (Bom)"
		emoji = "👍"
	} else if media >= 6.0 && media < 7.0 {
		classificacao = "D (Aceitável)"
		emoji = "📚"
	} else {
		classificacao = "F (Reprovado)"
		emoji = "❌"
	}

	fmt.Println("\n==========================================")
	fmt.Println("           RESULTADO DO ALUNO")
	fmt.Println("==========================================")
	fmt.Printf("Nome: %s\n", nome)
	fmt.Printf("Nota 1: %.1f\n", nota1)
	fmt.Printf("Nota 2: %.1f\n", nota2)
	fmt.Printf("Nota 3: %.1f\n", nota3)
	fmt.Printf("Média: %.1f\n", media)
	fmt.Printf("Classificação: %s %s\n", emoji, classificacao)
	fmt.Println("==========================================")
}
