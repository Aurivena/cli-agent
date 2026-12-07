package main

import (
	"cli-agent/router"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	envPath := os.Getenv("ENV_PATH")
	if envPath == "" {
		envPath = ".env"
	}
	if err := godotenv.Load(envPath); err != nil {
		log.Println("Файл .env не найден, используем системные переменные")
		return
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		fmt.Println("Задайте переменную окружения API_KEY")
		return
	}

	modelAI := os.Getenv("MODEL_AI")
	if modelAI == "" {
		fmt.Println("Задайте переменную окружения MODEL_AI	")
		return
	}

	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		fmt.Println("Задайте переменную окружения BASE_URL")
		return
	}

	for {
		router.Ask("Как дела", "text", modelAI, baseURL, apiKey)
	}
}
