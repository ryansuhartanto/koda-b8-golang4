package main

import (
	"fmt"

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

	found := users.SearchPerson(
		data,
		"M",
	)

	for _, user := range found {
		fmt.Println(user)
	}
}
