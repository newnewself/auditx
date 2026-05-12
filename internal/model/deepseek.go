package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

// -------------------------
type ChatChoice struct {
	Message ChatMessageResponse `json:"message"`
}

type ChatMessageResponse struct {
	Content string `json:"content"`
}

type ChatResponse struct {
	Choices []ChatChoice `json:"choices"`
	Usage   Usage        `json:"usage"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type AuditResult struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func CallDeepSeekAPI(ctx context.Context, req ChatRequest, apiKey string) (*ChatResponse, error) {
	jsonBytes, err := json.Marshal(req)
	if err != nil {
		//1. fmt.Errorf(...) — 造一个 error 值
		//2. return nil, err — 把这个 error 值还回去
		return nil, fmt.Errorf("JSON序列化失败: %w", err)
	}

	url := "https://api.deepseek.com/chat/completions"
	request, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBytes))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("调用DeepSeek API失败: %w", err)

	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("DeepSeek API返回非200状态码: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 API 响应失败: %w", err)
	}

	var chatResp ChatResponse

	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("解析API响应JSON失败: %w", err)
	}
	return &chatResp, nil
}
