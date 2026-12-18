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
	loadenv, loadcfg := load()

	if loadenv == nil || loadcfg == nil {
		return
	}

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
		if query == "exit" || query == "/quit" {
			return
		}

		fmt.Println("send user request")
		out, err := r.Ask(query, loadcfg.ConfigYaml.Setting.BIO)
		if err != nil {
			log.Error(err.Error())
			continue
		}
		log.Info(out)
	}

	if err := scanner.Err(); err != nil {
		log.Error(err)
	}
}

func load() (*bootstrap.Env, *bootstrap.Config) {
	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		log.Error(err)
		return nil, nil
	}
	log.Info("load env is successfuly")

	loadcfg, err := bootstrap.Loadcfg()
	if err != nil {
		log.Error(err)
		return nil, nil
	}
	log.Info("load config is successfuly")

	return loadenv, loadcfg
}

func getScan() *bufio.Scanner {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	return scanner
}
