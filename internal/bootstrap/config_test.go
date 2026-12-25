package bootstrap

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("package_memory.json", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, url, bio string
		limit          int
		field          string
		requiresKey    bool
	}{
		{"latin", "https://example.org", strings.Repeat("a", 400), -1, "", true},
		{"latin over", "http://localhost", strings.Repeat("a", 401), 0, "setting.bio", false},
		{"cyrillic", "http://[::1]:11434", strings.Repeat("я", 200), 3, "", false},
		{"cyrillic over", "http://localhost", strings.Repeat("я", 201), 2, "setting.bio", false},
		{"single", "http://localhost", "", 1, "max_len_messages_in_history", false},
		{"negative", "http://localhost", "", -2, "max_len_messages_in_history", false},
		{"empty", "", "", 0, "ai.url", false},
		{"relative", "foo", "", 0, "ai.url", false},
		{"scheme", "ftp://localhost", "", 0, "ai.url", false},
		{"port", "https://example.org:65536", "", 0, "ai.url", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := fmt.Sprintf("ai:\n  model_ai: sample\n  url: %q\nsetting:\n  bio: %q\n  max_len_messages_in_history: %d", tc.url, tc.bio, tc.limit)
			if err := os.WriteFile("config.yaml", []byte(cfg), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := Loadcfg()
			if tc.field != "" {
				if err == nil || !strings.Contains(err.Error(), tc.field) {
					t.Fatalf("expected %s, got %v", tc.field, err)
				}
			} else if err != nil || got.RequireAPIKey != tc.requiresKey {
				t.Fatalf("cfg=%v err=%v", got, err)
			}
		})
	}
}
func TestKey(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("API_KEY", "")
	if err := os.WriteFile(".env", []byte("API_KEY= "), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Loadenv(true); err == nil {
		t.Error("expected missing key error")
	}
	if _, err := Loadenv(false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env", []byte("API_KEY=file"), 0600); err != nil {
		t.Fatal(err)
	}
	env, err := Loadenv(true)
	if err != nil || env.ApiKey != "file" {
		t.Fatal("failed to read .env")
	}
	t.Setenv("API_KEY", "process")
	env, err = Loadenv(true)
	if err != nil || env.ApiKey != "process" {
		t.Fatal("environment must take priority")
	}
}
