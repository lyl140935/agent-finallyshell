package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const agentAPIKeyName = "agent/api-key"

type agentModelFetcher func(ctx context.Context, endpoint, key string) ([]string, error)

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

func agentModelsEndpoint(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, "/chat/completions") {
		base = strings.TrimRight(strings.TrimSuffix(base, "/chat/completions"), "/")
	}
	if strings.HasSuffix(base, "/models") {
		return base
	}
	return base + "/models"
}

func canAutoFetchAgentModels(endpoint, key string) bool {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return false
	}
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	if strings.TrimSpace(key) != "" {
		return true
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

type agentModelEntry struct {
	ID string `json:"id"`
}

type agentModelsResponse struct {
	Data   []agentModelEntry `json:"data"`
	Models []agentModelEntry `json:"models"`
	Error  json.RawMessage   `json:"error,omitempty"`
}

func parseAgentAPIError(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	var obj struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &obj) == nil && strings.TrimSpace(obj.Message) != "" {
		return strings.TrimSpace(obj.Message)
	}
	var msg string
	if json.Unmarshal(raw, &msg) == nil && strings.TrimSpace(msg) != "" {
		return strings.TrimSpace(msg)
	}
	return ""
}

func listAgentModels(ctx context.Context, endpoint, key string) ([]string, error) {
	target := agentModelsEndpoint(endpoint)
	if target == "" {
		return nil, errors.New("agent endpoint is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	if k := strings.TrimSpace(key); k != "" {
		req.Header.Set("Authorization", "Bearer "+k)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	var entries []agentModelEntry
	var result agentModelsResponse
	unmarshalErr := json.Unmarshal(data, &result)
	if unmarshalErr == nil {
		if msg := parseAgentAPIError(result.Error); msg != "" {
			return nil, errors.New(msg)
		}
		entries = result.Data
		if len(entries) == 0 {
			entries = result.Models
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API returned HTTP %s", resp.Status)
	}
	if unmarshalErr != nil {
		var list []agentModelEntry
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, fmt.Errorf("invalid API response: %w", unmarshalErr)
		}
		entries = list
	}
	seen := make(map[string]struct{}, len(entries))
	models := make([]string, 0, len(entries))
	for _, entry := range entries {
		id := strings.TrimSpace(entry.ID)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, id)
	}
	slices.SortFunc(models, func(a, b string) int {
		if cmp := strings.Compare(strings.ToLower(a), strings.ToLower(b)); cmp != 0 {
			return cmp
		}
		return strings.Compare(a, b)
	})
	return models, nil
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
