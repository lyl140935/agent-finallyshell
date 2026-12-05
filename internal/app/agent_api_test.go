package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestAgentEndpoint(t *testing.T) {
	for _, test := range []struct {
		base string
		want string
	}{
		{"https://example.test/v1", "https://example.test/v1/chat/completions"},
		{"https://example.test/v1/", "https://example.test/v1/chat/completions"},
		{"https://example.test/v1/chat/completions", "https://example.test/v1/chat/completions"},
	} {
		if got := agentEndpoint(test.base); got != test.want {
			t.Errorf("agentEndpoint(%q) = %q, want %q", test.base, got, test.want)
		}
	}
}

func TestCallAgentOpenAICompatibleResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("authorization = %q", got)
		}
		var request agentChatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if request.Model != "test-model" || len(request.Messages) != 1 {
			t.Errorf("request = %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":" answer "}}]}`))
	}))
	defer server.Close()

	answer, err := callAgent(context.Background(), server.URL+"/v1", "test-model", "test-key", []agentMessage{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if answer != "answer" {
		t.Fatalf("answer = %q", answer)
	}
}

func TestCallAgentRejectsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"bad request"}}`))
	}))
	defer server.Close()

	if _, err := callAgent(context.Background(), server.URL, "test-model", "test-key", nil); err == nil || err.Error() != "bad request" {
		t.Fatalf("error = %v", err)
	}
}

func TestAgentModelsEndpoint(t *testing.T) {
	for _, test := range []struct {
		base string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"https://example.test/v1", "https://example.test/v1/models"},
		{"https://example.test/v1/", "https://example.test/v1/models"},
		{"https://example.test/v1/chat/completions", "https://example.test/v1/models"},
		{"https://example.test/v1/models", "https://example.test/v1/models"},
	} {
		if got := agentModelsEndpoint(test.base); got != test.want {
			t.Errorf("agentModelsEndpoint(%q) = %q, want %q", test.base, got, test.want)
		}
	}
}

func TestCanAutoFetchAgentModels(t *testing.T) {
	for _, test := range []struct {
		endpoint string
		key      string
		want     bool
	}{
		{"https://api.example.test/v1", "sk-123", true},
		{"https://api.example.test/v1", "", false},
		{"http://localhost:11434/v1", "", true},
		{"http://127.0.0.1:11434/v1", "", true},
		{"not-a-url", "sk-123", false},
		{"ftp://example.test/v1", "sk-123", false},
		{"", "sk-123", false},
	} {
		if got := canAutoFetchAgentModels(test.endpoint, test.key); got != test.want {
			t.Errorf("canAutoFetchAgentModels(%q, %q) = %v, want %v", test.endpoint, test.key, got, test.want)
		}
	}
}

func TestListAgentModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q, want /v1/models", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"gpt-6.2-sol"},{"id":"claude-sonnet-4"},{"id":"gpt-6.2-sol"},{"id":"  "}]}`))
	}))
	defer server.Close()

	models, err := listAgentModels(context.Background(), server.URL+"/v1/chat/completions", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"claude-sonnet-4", "gpt-6.2-sol"}
	if !slices.Equal(models, want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
}

func TestListAgentModelsArrayAndNoKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("unexpected authorization header %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":"qwen2.5"},{"id":"llama3.2"}]`))
	}))
	defer server.Close()

	models, err := listAgentModels(context.Background(), server.URL+"/v1", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"llama3.2", "qwen2.5"}
	if !slices.Equal(models, want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
}

func TestListAgentModelsErrors(t *testing.T) {
	t.Run("api error json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
		}))
		defer server.Close()

		if _, err := listAgentModels(context.Background(), server.URL+"/v1", "bad"); err == nil || err.Error() != "invalid api key" {
			t.Fatalf("error = %v, want invalid api key", err)
		}
	})
	t.Run("non-json http error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`<html>500 error</html>`))
		}))
		defer server.Close()

		if _, err := listAgentModels(context.Background(), server.URL+"/v1", "key"); err == nil || !strings.Contains(err.Error(), "500") {
			t.Fatalf("error = %v, want HTTP 500 error", err)
		}
	})
}
