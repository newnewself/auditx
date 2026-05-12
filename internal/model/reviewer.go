package model

import "context"

// Reviewer 审核器接口——任何审核方式只要实现 Review 方法即可
type Reviewer interface {
	Review(ctx context.Context, task Task) (AuditResult, error)
}
