package function

import (
	"encoding/json"
	"log"
	"os"
)

func Loadlist() []List {
	data, err := os.ReadFile(dbFile)
	if os.IsNotExist(err) {
		return []List{}
	} else if err != nil {
		log.Fatal("Критическая ошибка чтения файла: ", err)
	}

	if len(data) == 0 {
		return []List{}
	}

	var wastes []List
	err = json.Unmarshal(data, &wastes)
	if err != nil {
		log.Fatal("Ошибка парсинга JSON: ", err)
	}
	return wastes
}
