package netR

import (
	"bytes"
	"cli-agent/internal/models"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func RequestNewContext(ctx context.Context, client *http.Client, payload []byte, apiKey, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("request exceeded timeout: %w", err)
		}
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, models.ErrToManyRequest
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("[ERROR] StatusCode %d: %s", resp.StatusCode, body)
	}

	return resp.Body, nil
}
