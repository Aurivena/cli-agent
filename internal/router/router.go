package router

import (
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/models"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"charm.land/log/v2"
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
func (r *Router) Ask(msg, bio string) (*models.Print, error) {
	var isBool bool

	rq := r.buildRequest()
	rq.Messages = buildMessages(bio, msg, r.memory.Get(), r.historyChat.Get())
	payload, err := json.Marshal(rq)
	if err != nil {
		return nil, err
	}

	var content string
	if rq.Stream {
		content, err = attempts(context.Background(), payload, r.requestStreamON)
		if err != nil {
			return nil, err
		}

	} else {
		content, err = attempts(context.Background(), payload, r.requestStreamOFF)
		if err != nil {
			return nil, err
		}
		isBool = true
	}
	r.historyAppend(content, msg)
	return &models.Print{
		Content: content,
		Stream:  isBool,
	}, nil
}

func (r *Router) historyAppend(assistantInput, userInput string) {
	assistantOutput := models.Message{
		Role: models.RoleAssistant,
		Content: []models.Content{
			{
				Type: models.ContentTypeText,
				Text: assistantInput,
			},
		},
	}

	userOutput := models.Message{
		Role: models.RoleUser,
		Content: []models.Content{
			{
				Type: models.ContentTypeText,
				Text: userInput,
			},
		},
	}

	r.historyChat.Append(assistantOutput, userOutput)
}

func attempts(ctx context.Context, payload []byte, request func(ctx context.Context, payload []byte) (string, error)) (string, error) {
	const attempts = 3
	var output string
	var err error
	for range attempts {
		output, err = request(ctx, payload)
		if err != nil {
			if errors.Is(err, models.ErrToManyRequest) {
				log.Warn(models.ErrToManyRequest.Error() + " Waiting 60 second and Retry!")
				time.Sleep(60 * time.Second)
				continue
			}
			return "", err
		}
		break
	}
	return output, nil
}
