package function

import (
	"encoding/json"
	"log"
	"os"
)

func Savewastes(wastes []List) {
	data, err := json.MarshalIndent(wastes, "", "  ")
	if err != nil {
		log.Fatal("Критическая ошибка1 ", err)
	}
	err = os.WriteFile(dbFile, data, 0644)
	if err != nil {
		log.Fatal("Ошибка записи в файл! ", err)
	}
}
