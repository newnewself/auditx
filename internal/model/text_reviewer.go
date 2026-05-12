package model

import (
	"context"
	"encoding/json"
)

// TextReviewer 文本审核器，实现 Reviewer 接口
type TextReviewer struct {
	apiKey       string
	systemPrompt string
}

func NewTextReviewer(apiKey, systemPrompt string) *TextReviewer {
	return &TextReviewer{apiKey: apiKey, systemPrompt: systemPrompt}
}

func (r *TextReviewer) Review(ctx context.Context, task Task) (AuditResult, error) {
	chatReq := ChatRequest{
		Model: "deepseek-chat",
		Messages: []ChatMessage{
			{Role: "system", Content: r.systemPrompt},
			{Role: "user", Content: task.Content},
		},
	}

	resp, err := CallDeepSeekAPI(ctx, chatReq, r.apiKey)
	if err != nil {
		return AuditResult{}, err
	}

	llmResult := resp.Choices[0].Message.Content

	var auditResult AuditResult
	if err := json.Unmarshal([]byte(llmResult), &auditResult); err != nil {
		return AuditResult{}, err
	}
	return auditResult, nil
}
