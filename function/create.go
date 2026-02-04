package function

import (
	"fmt"
	"log"
	"time"
)

const dbFile = "fin.json"

type List struct {
	ID          int       `json: "id"`
	Description string    `json: "descrition"`
	Amount      int       `json: "amout"`
	CreatedAt   time.Time `json: "CreatedAt"`
}

func Add(description string, amount int) {
	if amount < 0 {
		log.Fatal("Число должно быть целым!")
	}

	wastes := Loadlist()
	maxID := 0

	for _, waste := range wastes {
		if waste.ID > maxID {
			maxID = waste.ID
		}
	}
	newWaste := List{
		ID:          maxID + 1,
		Description: description,
		Amount:      amount,
		CreatedAt:   time.Now(),
	}

	wastes = append(wastes, newWaste)
	Savewastes(wastes)
	fmt.Println("Трата добавлена! ID: ", newWaste.ID)
}
