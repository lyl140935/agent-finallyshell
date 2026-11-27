package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const agentAPIKeyName = "agent/api-key"

type agentMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type agentChatRequest struct {
	Model    string         `json:"model"`
	Messages []agentMessage `json:"messages"`
}

type agentChatResponse struct {
	Choices []struct {
		Message agentMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func agentEndpoint(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

func callAgent(ctx context.Context, endpoint, model, key string, messages []agentMessage) (string, error) {
	if strings.TrimSpace(endpoint) == "" || strings.TrimSpace(model) == "" || strings.TrimSpace(key) == "" {
		return "", errors.New("agent settings are incomplete")
	}
	body, err := json.Marshal(agentChatRequest{Model: model, Messages: messages})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, agentEndpoint(endpoint), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	var result agentChatResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("invalid API response: %w", err)
	}
	if result.Error != nil {
		return "", errors.New(result.Error.Message)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("API returned HTTP %s", resp.Status)
	}
	if len(result.Choices) == 0 {
		return "", errors.New("API returned no choices")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}
