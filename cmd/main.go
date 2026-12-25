package main

import (
	"bufio"
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/router"
	"cli-agent/internal/tools"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"charm.land/log/v2"
)

func main() {
	if err := run(); err != nil {
		log.Error(err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := bootstrap.Loadcfg()
	if err != nil {
		return err
	}
	env, err := bootstrap.Loadenv(cfg.RequireAPIKey)
	if err != nil {
		return err
	}

	settings := cfg.ConfigYaml.Setting
	history := brain.NewHistory(settings.MaxLenMessagesInHistory)
	memory := brain.NewMemory(cfg.Sentences.Sentences)
	r := router.NewRouter(history, memory, cfg.ConfigYaml.AI, env.ApiKey)
	wr := tools.NewLog("logs/answer.txt")
	if err := wr.Write("CLI ready", tools.INFO); err != nil {
		return err
	}

	scanner := getScan()
	for {
		fmt.Fprintln(os.Stderr, settings.MessageAI)
		fmt.Fprint(os.Stderr, "Request: ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("stdin: %w", err)
			}
			return nil
		}
		query := strings.TrimSpace(scanner.Text())
		switch query {
		case "/exit", "/quit":
			return nil
		case "":
			continue
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		answer, err := r.Ask(ctx, query, settings.BIO)
		stop()
		if err != nil {
			if logErr := wr.Write(err.Error(), tools.ERROR); logErr != nil {
				return fmt.Errorf("%w (writing log: %v)", err, logErr)
			}
			continue
		}
		if !cfg.ConfigYaml.AI.Stream {
			if _, err := fmt.Fprintln(os.Stdout, answer); err != nil {
				return err
			}
			if err := wr.Append(answer, tools.INFO); err != nil {
				return err
			}
		}
	}
}

func getScan() *bufio.Scanner {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	return scanner
}
