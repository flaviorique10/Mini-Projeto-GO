package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
)

func calcularEstatisticas(nums []int) (int, int, float64) {
	if len(nums) == 0 {
		return 0, 0, 0.0
	}

	min := nums[0]
	max := nums[0]
	soma := 0

	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		soma += n
	}
	media := float64(soma) / float64(len(nums))
	return min, max, media
}

func divisaoSegura(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("erro: não é possível dividir por zero")
	}
	return float64(a) / float64(b), nil
}

func main() {
	numeros := []int{}
	var opcao int

	for {
		fmt.Println("\n--- Gerenciador de Números ---")
		fmt.Println("1) Adicionar número")
		fmt.Println("2) Listar números")
		fmt.Println("3) Remover por índice")
		fmt.Println("4) Estatísticas")
		fmt.Println("5) Divisão segura")
		fmt.Println("6) Limpar lista")
		fmt.Println("7) Exibir apenas pares")
		fmt.Println("8) Ordenar lista")
		fmt.Println("9) Exportar para TXT")
		fmt.Println("0) Sair")
		fmt.Print("Escolha uma opção: ")
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			var novoNum int
			fmt.Print("Digite o número: ")
			fmt.Scanln(&novoNum)
			if novoNum < 0 {
				fmt.Println("Erro: Não é permitido adicionar números negativos.")
			} else {
				numeros = append(numeros, novoNum)
				fmt.Println("Número adicionado!")
			}

		case 2:
			fmt.Println("Números na lista:", numeros)

		case 3:
			var indice int
			fmt.Print("Digite o índice para remover: ")
			fmt.Scanln(&indice)
			if indice >= 0 && indice < len(numeros) {
				numeros = append(numeros[:indice], numeros[indice+1:]...)
				fmt.Println("Removido com sucesso!")
			} else {
				fmt.Println("Índice inválido!")
			}

		case 4:
			if len(numeros) == 0 {
				fmt.Println("A lista está vazia.")
			} else {
				min, max, media := calcularEstatisticas(numeros)
				fmt.Printf("Mínimo: %d\nMáximo: %d\nMédia: %.2f\n", min, max, media)
			}

		case 5:
			var n1, n2 int
			fmt.Print("Digite o dividendo: ")
			fmt.Scanln(&n1)
			fmt.Print("Digite o divisor: ")
			fmt.Scanln(&n2)

			resultado, err := divisaoSegura(n1, n2)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("Resultado da divisão: %.2f\n", resultado)
			}

		case 6:
			numeros = []int{}
			fmt.Println("Lista limpa!")

		case 7:
			fmt.Print("Números pares na lista: ")
			for _, n := range numeros {
				if n%2 == 0 {
					fmt.Printf("%d ", n)
				}
			}
			fmt.Println()

		case 8:
			var ordem int
			fmt.Println("1) Crescente")
			fmt.Println("2) Decrescente")
			fmt.Print("Escolha a ordem: ")
			fmt.Scanln(&ordem)

			if ordem == 1 {
				sort.Ints(numeros)
				fmt.Println("Lista ordenada de forma crescente!")
			} else if ordem == 2 {
				sort.Slice(numeros, func(i, j int) bool {
					return numeros[i] > numeros[j]
				})
				fmt.Println("Lista ordenada de forma decrescente!")
			} else {
				fmt.Println("Opção inválida.")
			}

		case 9:
			if len(numeros) == 0 {
				fmt.Println("A lista está vazia.")
			} else {
				texto := "Números armazenados:\n"
				for _, n := range numeros {
					texto += fmt.Sprintf("%d\n", n)
				}
				err := os.WriteFile("numeros.txt", []byte(texto), 0644)
				if err != nil {
					fmt.Println("Erro ao exportar:", err)
				} else {
					fmt.Println("Exportado com sucesso para 'numeros.txt'!")
				}
			}

		case 0:
			fmt.Println("Saindo...")
			return

		default:
			fmt.Println("Opção inválida.")
		}
	}
}
