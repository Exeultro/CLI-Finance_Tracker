package function

import (
	"fmt"
)

func Listdate(year int) {
	wastes := Loadlist()
	found := false
	var sum int
	for _, waste := range wastes {
		if waste.CreatedAt.Year() == year {
			found = true
			fmt.Println("ID: ", waste.ID, "Год: ", year, "Описание: ", waste.Description, "Сумма: ", waste.Amount)
			sum += waste.Amount
		}
	}

	if !found {
		fmt.Println("Траты за ", year, " год не найдены!")
		return
	}

	fmt.Println("Общая сумма: ", sum)
}
