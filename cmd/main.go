package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/router"
	"fmt"
	"os"

	"charm.land/log/v2"
)

func main() {
	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load env is successfuly")

	loadcfg, err := bootstrap.Loadecfg()
	if err != nil {
		log.Error(err)
		return
	}
	log.Info("load config is successfuly")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println(loadcfg.FirstMesage)
		fmt.Print("Request: ")
		query, err := reader.ReadString('\n')
		if err != nil {
			log.Error("Error while processing the request!!!")
			continue
		}
		log.Info("send user request")
		out, err := router.Ask(query, "text", loadenv.ModelAI, loadenv.BaseURL, loadenv.ApiKey)
		if err != nil {
			log.Error(err.Error())
			continue
		}
		log.Info(out)
	}
}
