package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/router"
	"errors"
	"fmt"
	"io"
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

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println(loadcfg.ConfigYaml.Setting.MessageAI)
		fmt.Print("Request: ")
		query, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			log.Error(err)
			continue
		}
		query = strings.TrimSpace(query)
		if query == "" {
			continue
		}
		if query == "exit" || query == "/quit" {
			return
		}
		log.Info("send user request")
		out, err := r.Ask(query, loadcfg.ConfigYaml.Setting.BIO)
		if err != nil {
			log.Error(err.Error())
			continue
		}
		log.Info(out)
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
