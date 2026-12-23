package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/router"
	"cli-agent/internal/tools"
	"fmt"
	"os"
	"strings"

	"charm.land/log/v2"
)

func main() {
	wr := tools.NewLog("logs/answer.txt")

	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load env is successfuly")
	if err := wr.Write("load env is successfuly", tools.INFO); err != nil {
		log.Error(err)
		return
	}

	loadcfg, err := bootstrap.Loadcfg()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load config is successfuly")
	if err := wr.Write("load config is successfuly", tools.INFO); err != nil {
		log.Error(err)
		return
	}

	historyChat := brain.NewHistory(loadcfg.ConfigYaml.Setting.MaxLenMessagesInHistory)
	memory := brain.NewMemory(loadcfg.Sentences.Sentences)

	r := router.NewRouter(historyChat, memory, loadcfg.ConfigYaml.AI, loadenv.ApiKey)
	log.Info("load router is successfuly")
	if err := wr.Write("load router is successfuly", tools.INFO); err != nil {
		log.Error(err)
		return
	}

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
			if err := wr.Write("You request is nil", tools.INFO); err != nil {
				log.Error(err)
				return
			}
			continue
		}

		fmt.Println("send user request")
		out, err := r.Ask(query, loadcfg.ConfigYaml.Setting.BIO)
		if err != nil {
			if err := wr.Write(err.Error(), tools.ERROR); err != nil {
				log.Error(err)
				return
			}
			continue
		}
		if out.Stream {
			if err := wr.Write("\n"+out.Content, tools.INFO); err != nil {
				log.Error(err)
				return
			}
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
