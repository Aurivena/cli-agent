package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/router"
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

	r := router.NewRouter(5, loadenv.ApiKey, loadenv.BaseURL, loadenv.ModelAI)
	log.Info("load network is successfuly")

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
		out, err := r.Ask(query, "text", loadcfg.BIO)
		if err != nil {
			log.Error(err.Error())
			continue
		}
		log.Info(out)
	}
}
