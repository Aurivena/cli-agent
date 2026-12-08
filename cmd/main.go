package main

import (
	"bufio"
	"cli-agent/router"
	"fmt"
	"os"
)

func main() {
	apiKey := os.Getenv("API_KEY")
	modelAI := os.Getenv("MODEL_AI")
	baseURL := os.Getenv("BASE_URL")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("Введите свой запрос *_*")
		fmt.Print("Запрос: ")
		query, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Проблема при обработке запроса!!!")
			continue
		}
		out, err := router.Ask(query, "text", modelAI, baseURL, apiKey)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(out)
	}
}
