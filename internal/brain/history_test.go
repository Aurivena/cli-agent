package brain

import (
	"cli-agent/internal/models"
	"testing"
)

func TestHistoryPairs(t *testing.T) {
	for limit, want := range map[int]string{-1: "aAbBcC", 0: "aAbBcC", 2: "cC", 3: "cC", 4: "bBcC"} {
		history := NewHistory(limit)
		for _, pair := range []string{"aA", "bB", "cC"} {
			history.Append(models.Message{Role: models.RoleUser, Content: []models.Content{{Text: pair[:1]}}}, models.Message{Role: models.RoleAssistant, Content: []models.Content{{Text: pair[1:]}}})
		}
		var got string
		for _, msg := range history.Get() {
			got += msg.Content[0].Text
		}
		if got != want {
			t.Errorf("limit %d: got %q want %q", limit, got, want)
		}
	}
}
