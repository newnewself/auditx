package model

import "context"

// ImageReviewer 图片审核器（占位实现，后续对接 Qwen-VL 等多模态模型）
type ImageReviewer struct {
	apiKey string
}

func NewImageReviewer(apiKey string) *ImageReviewer {
	return &ImageReviewer{apiKey: apiKey}
}

func (r *ImageReviewer) Review(ctx context.Context, task Task) (AuditResult, error) {
	// 占位：暂不调用真实图片审核模型
	// 后续替换为 Qwen-VL / GPT-4V API 调用
	return AuditResult{
		Status: "approved",
		Reason: "图片审核功能开发中，默认通过",
	}, nil
}
