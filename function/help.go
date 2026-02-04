package function

import "fmt"

func Help() {
	fmt.Println("Это финансовый трекер! Здесь вы можете записывать и управлять тратами.")
	fmt.Println("Команды:")
	fmt.Println("Структура выполнения команд: go run ./main.go /commands/ 'args'")
	fmt.Println("add 'description' 'amount' -- Создания ")
	fmt.Println("alllist -- показать все траты")
	fmt.Println("list 'args' -- args - год, за который вы хотите посмотреть траты")
	fmt.Println("delete id -- удалить какую-то трату по айди")
}
