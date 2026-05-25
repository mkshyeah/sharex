package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type OllamaService struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewOllamaService(baseURL, model string) *OllamaService {
	return &OllamaService{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

type ollamaReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResp struct {
	Response string `json:"response"`
}

var reTag = regexp.MustCompile(`#?([a-zA-Zа-яёА-ЯЁ0-9_]{2,30})`)

// SuggestHashtags asks Ollama to generate hashtags for the given post content.
func (s *OllamaService) SuggestHashtags(ctx context.Context, content string) ([]string, error) {
	prompt := fmt.Sprintf(`You are a social media hashtag generator. Generate exactly 5 relevant hashtags for this post. Return ONLY the hashtags separated by spaces, starting with #, no explanation, no extra text.

Post: %s

Hashtags:`, content)

	body, _ := json.Marshal(ollamaReq{Model: s.model, Prompt: prompt, Stream: false})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		s.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama unavailable: %w", err)
	}
	defer resp.Body.Close()

	var result ollamaResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return extractHashtags(result.Response), nil
}

// IsAvailable checks if Ollama is reachable.
func (s *OllamaService) IsAvailable(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/api/tags", nil)
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func extractHashtags(text string) []string {
	text = strings.TrimSpace(text)
	seen := make(map[string]bool)
	var out []string
	for _, m := range reTag.FindAllStringSubmatch(text, -1) {
		tag := strings.ToLower(m[1])
		if !seen[tag] && len(tag) >= 2 {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	if len(out) > 7 {
		out = out[:7]
	}
	return out
}
