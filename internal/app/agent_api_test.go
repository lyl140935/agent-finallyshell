package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
