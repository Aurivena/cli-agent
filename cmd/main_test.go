package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCLI(t *testing.T) {
	if os.Getenv("CLI_AGENT_TEST_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("wrong authorization")
		}
		if r.URL.Path == "/stream" {
			fmt.Fprintln(w, `data: {"choices":[{"delta":{"content":"answer"}}]}`)
			fmt.Fprintln(w, "data:[DONE]")
			return
		}
		fmt.Fprintln(w, `{"choices":[{"message":{"content":"answer"}}]}`)
	}))
	defer server.Close()
	config := "ai:\n  model_ai: test\n  url: " + server.URL
	for _, tc := range []struct {
		name, cfg, input, output, diagnostic string
		code, requests                       int
	}{
		{"plain", config, "hello\n/exit\n", "answer\n", "Request:", 0, 1},
		{"stream", config + "/stream\n  stream: true", "hello\n/exit\n", "answer\n", "Request:", 0, 1},
		{"blank", config, "\n   \n/exit\n", "", "Request:", 0, 0},
		{"eof", config, "", "", "Request:", 0, 0},
		{"broken", "ai: [", "", "", "config.yaml", 1, 0},
		{"missing model", "ai: {}", "", "", "ai.model_ai", 1, 0},
		{"scanner", config, strings.Repeat("x", 1024*1024+1), "", "stdin", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls.Store(0)
			dir := t.TempDir()
			for name, data := range map[string]string{"config.yaml": tc.cfg, "package_memory.json": "{}"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCLI$")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "CLI_AGENT_TEST_CHILD=1", "API_KEY=test-key")
			cmd.Stdin = strings.NewReader(tc.input)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if cmd.ProcessState == nil {
				t.Fatal(err)
			}
			if cmd.ProcessState.ExitCode() != tc.code || stdout.String() != tc.output || !strings.Contains(stderr.String(), tc.diagnostic) || strings.Contains(stderr.String(), "answer") || int(calls.Load()) != tc.requests {
				t.Fatalf("err=%v stdout=%q stderr=%q requests=%d", err, stdout.String(), stderr.String(), calls.Load())
			}
		})
	}
}
