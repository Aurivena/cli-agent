package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/router"
	"fmt"
	"os"
)

func main() {
	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		fmt.Println(err)
		return
	}
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("Введите свой запрос *_*")
		fmt.Print("Запрос: ")
		query, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Проблема при обработке запроса!!!")
			continue
		}
		out, err := router.Ask(query, "text", loadenv.ModelAI, loadenv.BaseURL, loadenv.ApiKey)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	}
}
