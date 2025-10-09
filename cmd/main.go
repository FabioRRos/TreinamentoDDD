package main

import (
	"fmt"
	"strconv"

	"github.com/fabioros/ddd/domain/entity"
	"github.com/fabioros/ddd/domain/repositoy"
	"github.com/fabioros/ddd/domain/services"
	"github.com/fabioros/ddd/infrastructure/datastore"
)

func main() {
	// Inicializa o datastore (banco em memória)
	ds := datastore.NewDatastore()

	// Inicializa o repositório (passando ponteiro)
	repo := repositoy.NewProductRepository(ds)

	// Inicializa o service
	service := services.NewProductService(repo)

	outwhile := false

	for !outwhile {
		var produto entity.Product
		var input string
		var err error

		fmt.Println("=== Cadastro de Produto ===")

		fmt.Print("ID do Produto: ")
		fmt.Scanln(&input)
		produto.IdProduct, err = strconv.Atoi(input)
		if err != nil {
			fmt.Println("Formato de entrada do Id inválido")
			continue
		}

		fmt.Print("Nome do Produto: ")
		fmt.Scanln(&produto.NameProduct)

		fmt.Print("Código de Barras: ")
		fmt.Scanln(&produto.CodebarProduct)

		fmt.Print("Preço: ")
		fmt.Scanln(&input)
		produto.PriceProduct, err = strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Formato de entrada do preço inválido")
			continue
		}

		fmt.Print("Estoque: ")
		fmt.Scanln(&input)
		produto.StockProduct, err = strconv.Atoi(input)
		if err != nil {
			fmt.Println("Formato de entrada da quantidade inválido")
			continue
		}

		fmt.Print("Grupo: ")
		fmt.Scanln(&produto.GroupProduct)

		fmt.Print("Subgrupo: ")
		fmt.Scanln(&produto.SubgroupProduct)

		fmt.Print("Está habilitado?\n1 - Sim.\n2 - Não. \n")
		fmt.Scanln(&input)
		if input == "1" {
			produto.EnableProduct = true
		} else if input == "2" {
			produto.EnableProduct = false
		} else {
			fmt.Println("Formato de entrada para o estado inválido")
			continue
		}

		// Chama o service para criar o produto
		err = service.CreateProduct(&produto)
		if err != nil {
			fmt.Println("Erro ao cadastrar produto:", err)
			continue
		}

		fmt.Println("Produto cadastrado com sucesso!")
		outwhile = true
	}

	// Exibe produtos cadastrados
	productList := service.ViewProducts()
	fmt.Println("\n=== Lista de Produtos ===")
	for _, p := range productList {
		fmt.Printf("%+v\n", p)
	}
}
