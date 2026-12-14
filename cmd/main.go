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
	loadenv, loadcfg := load()

	if loadenv == nil || loadcfg == nil {
		return
	}

	r := router.NewRouter(loadcfg.MaxLenContext, loadenv.ApiKey, loadenv.BaseURL, loadenv.ModelAI)
	log.Info("load router is successfuly")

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

func load() (*bootstrap.Env, *bootstrap.Config) {
	loadenv, err := bootstrap.Loadenv()
	if err != nil {
		log.Error(err)
		return nil, nil
	}
	log.Info("load env is successfuly")

	loadcfg, err := bootstrap.Loadecfg()
	if err != nil {
		log.Error(err)
		return nil, nil
	}
	log.Info("load config is successfuly")

	return loadenv, loadcfg
}
