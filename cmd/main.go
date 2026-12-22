package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/router"
	"fmt"
	"os"
	"strings"

	"charm.land/log/v2"
)

func main() {
	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load env is successfuly")

	loadcfg, err := bootstrap.Loadcfg()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load config is successfuly")

	historyChat := brain.NewHistory(loadcfg.ConfigYaml.Setting.MaxLenMessagesInHistory)
	memory := brain.NewMemory(loadcfg.Sentences.Sentences)

	r := router.NewRouter(historyChat, memory, loadcfg.ConfigYaml.AI, loadenv.ApiKey)
	log.Info("load router is successfuly")

	scanner := getScan()

	for {
		fmt.Println(loadcfg.ConfigYaml.Setting.MessageAI)
		fmt.Print("Request: ")

		if !scanner.Scan() {
			break
		}

		query := strings.TrimSpace(scanner.Text())
		if query == "/exit" || query == "/quit" {
			return
		}

		if query == "" {
			log.Info("You request is nil")
			continue
		}

		fmt.Println("send user request")
		out, err := r.Ask(query, loadcfg.ConfigYaml.Setting.BIO)
		if err != nil {
			log.Error(err.Error())
			continue
		}
		if out.Stream {
			log.Info("\n" + out.Content)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Error(err)
	}
}

func getScan() *bufio.Scanner {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	return scanner
}
