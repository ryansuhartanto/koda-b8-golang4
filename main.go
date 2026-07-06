package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/ryansuhartanto/koda-b8-golang4/users"
)

var data = []string{
	"Lariyah Macy",
	"Lathan Suggs",
	"Louie Nagy",
	"Maiya Cornwell",
	"Elias Rice",
	"Rue Whitton",
	"Giovany Witter",
	"Brooklynne Flanders",
	"Cosette Franz",
	"Bernardo Barclay",
	"Jovanna Marmolejo",
	"Rowdy Troutman",
	"Julie Levy",
	"Khali Angeles",
	"Marlowe Schilling",
	"Cristofer Coppola",
	"Dayanna Desai",
	"Bishop Mock",
	"Eily Furlow",
	"Izaac Jeffrey",
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Masukan user yang ingin dicari: ")
	scanner.Scan()

	found := users.SearchPerson(
		data,
		scanner.Text(),
	)

	for _, user := range found {
		fmt.Println(user)
	}
}
