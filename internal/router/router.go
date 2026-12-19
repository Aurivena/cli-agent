package router

import (
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/tool"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"charm.land/log/v2"
)

const (
	attempts = 3
)

type Router struct {
	historyChat *brain.History
	memory      *brain.Memory
	ai          bootstrap.AI
	apiKey      string
	client      *http.Client
}

func NewRouter(historyChat *brain.History, memory *brain.Memory, ai bootstrap.AI, apiKey string) *Router {
	return &Router{
		historyChat: historyChat,
		memory:      memory,
		ai:          ai,
		apiKey:      apiKey,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}
func (r *Router) Ask(msg, bio string) (string, error) {
	var output *ChatResponse

	rq := r.buildRequest()
	rq.Messages = buildMessages(bio, msg, r.memory.Get(), r.historyChat.Get())
	payload, err := json.Marshal(rq)
	if err != nil {
		return "", err
	}

	if rq.Stream {
		for range attempts {
			output, err = r.requestStreamON(context.Background(), payload)
			if err != nil {
				if errors.Is(err, errToManyRequest) {
					log.Warn(errToManyRequest.Error() + " Retry!")
					continue
				}
				return "", err
			}
		}
	} else {
		for range attempts {
			output, err = r.requestStreamOFF(context.Background(), payload)
			if err != nil {
				if errors.Is(err, errToManyRequest) {
					log.Warn(errToManyRequest.Error() + " Retry!")
					continue
				}
				return "", err
			}
		}
	}

	content := output.Choices[0].Message.Content
	r.historyAppend(content, msg)
	return content, nil
}

func (r *Router) historyAppend(assistantInput, userInput string) {
	assistantOutput := tool.Message{
		Role: tool.RoleAssistant,
		Content: []tool.Content{
			{
				Type: tool.ContentTypeText,
				Text: assistantInput,
			},
		},
	}

	userOutput := tool.Message{
		Role: tool.RoleUser,
		Content: []tool.Content{
			{
				Type: tool.ContentTypeText,
				Text: userInput,
			},
		},
	}

	r.historyChat.Append(assistantOutput, userOutput)
}

func setHeader(req *http.Request, apiKey string) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
}
