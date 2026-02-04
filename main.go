package main

import (
	"CLI-fin/function"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {

		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 4 {
			fmt.Println("Ошибка: Указаны не все параметры(описание сумма)")
			return
		}
		description := os.Args[2]
		amount, err := strconv.Atoi(os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		function.Add(description, amount)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("ID должен быть числом")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		function.Delete(id)

	case "list":
		if len(os.Args) < 2 {
			fmt.Println("Не указаны аргументы!")
		}
		year, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		function.Listdate(year)

	case "alllist":
		list := function.Loadlist()
		fmt.Println("Список: ", list)
	case "help":
		function.Help()
	}

}
