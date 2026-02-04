package function

import "fmt"

func Delete(id int) {
	wastes := Loadlist()
	var newWaste []List
	found := false

	for _, waste := range wastes {
		if waste.ID == id {
			found = true
			continue
		}
		newWaste = append(newWaste, waste)
	}

	if !found {
		fmt.Println("Трата с ID: ", id, "Не найдена!")
		return
	}

	Savewastes(newWaste)
	fmt.Println("Трата с ID: ", id, "Удалена!")
}
