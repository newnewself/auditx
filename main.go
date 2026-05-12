package main

import (
	"bytes"
	"auditx/internal/config"
	"auditx/internal/model"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config/config.yaml"
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic(err)
	}

	db, err := model.InitDB(cfg.DB)
	if err != nil {
		panic(err)
	}
	slog.Info("数据库连接成功")

	rdb := model.InitRedis(cfg.Redis)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err = rdb.Ping(ctx).Err()
	if err != nil {
		panic(err)
	}
	slog.Info("Redis 连接成功")

	apiKey := os.Getenv("DEEPSEEK_API_KEY")

	systemPrompt := "你是一个内容安全审核员。判断用户提交的文字是否违规。\n" +
		"违规标准（满足以下任一才算违规）：\n" +
		"- 广告推广：包含联系方式、链接、促销文案\n" +
		"- 色情低俗：含有色情描写或性暗示\n" +
		"- 暴力恐怖：威胁、暴力宣扬、恐怖主义\n" +
		"- 违法信息：诈骗、赌博、毒品相关信息\n\n" +
		"不违规的内容（正常通过）：\n" +
		"- 日常对话、心情分享、商品正常描述\n" +
		"- 新闻资讯、知识科普、技术讨论\n\n" +
		"只回复JSON（不要多余内容）：\n" +
		"{\"status\":\"approved\",\"reason\":\"审核通过\"}\n" +
		"{\"status\":\"rejected\",\"reason\":\"具体违规原因\"}"

	textReviewer := model.NewCachedReviewer(
		model.NewTextReviewer(apiKey, systemPrompt),
		rdb,
		1*time.Hour,
	)
	imageReviewer := model.NewCachedReviewer(
		model.NewImageReviewer(apiKey),
		rdb,
		1*time.Hour,
	)

	reviewers := map[string]model.Reviewer{
		"text":  textReviewer,
		"image": imageReviewer,
	}

	taskChan := make(chan model.Task, 6)
	limiter := model.NewRateLimiter(3)

	for i := 1; i <= 3; i++ {
		go worker(ctx, i, taskChan, limiter, reviewers, cfg)
	}

	slog.Info("AuditX 启动完成", "workers", 3, "rate", 3)

	go func() {
		for {
			select {
			case <-ctx.Done():
				close(taskChan)
				return
			default:
			}

			result, err := rdb.BLPop(ctx, 1*time.Second, "task_queue").Result()
			if err != nil {
				continue
			}
			taskID := result[1]

			id, err := strconv.ParseUint(taskID, 10, 64)
			if err != nil {
				slog.Warn("taskID转换失败", "taskID", taskID, "error", err)
				continue
			}

			var task model.Task
			err = db.First(&task, uint(id)).Error
			if err != nil {
				slog.Warn("查询任务失败", "taskID", id, "error", err)
				continue
			}
			slog.Info("拿到任务", "taskID", task.ID, "type", task.ContentType)

			taskChan <- task
		}
	}()

	<-ctx.Done()
	slog.Info("收到退出信号，等待当前任务完成...")
	close(taskChan)
	slog.Info("AuditX 已退出")
}

func worker(ctx context.Context, id int, taskChan chan model.Task, limiter *model.RateLimiter, reviewers map[string]model.Reviewer, cfg *config.Config) {
	for task := range taskChan {
		slog.Info("开始审核", "worker", id, "taskID", task.ID, "type", task.ContentType)

		reviewer := reviewers[task.ContentType]
		if reviewer == nil {
			reviewer = reviewers["text"]
		}

		llmCtx, llmCancel := context.WithTimeout(ctx, 30*time.Second)

		if err := limiter.Wait(llmCtx); err != nil {
			slog.Warn("等令牌超时", "worker", id, "error", err)
			llmCancel()
			continue
		}

		auditResult, err := reviewer.Review(llmCtx, task)
		llmCancel()
		if err != nil {
			slog.Error("AI审核失败", "worker", id, "taskID", task.ID, "error", err)
			continue
		}
		slog.Info("AI审核结果", "worker", id, "taskID", task.ID, "status", auditResult.Status, "reason", auditResult.Reason)

		cb := model.CallbackRequest{
			TaskID: uint(task.ID),
			Status: auditResult.Status,
			Result: auditResult.Reason,
		}

		body, _ := json.Marshal(cb)

		contentGuardURL := os.Getenv("CONTENTGUARD_URL")
		if contentGuardURL == "" {
			contentGuardURL = "http://localhost:8080"
		}

		h := hmac.New(sha256.New, []byte(cfg.Admin.CallbackSecret))
		h.Write(body)
		signature := hex.EncodeToString(h.Sum(nil))

		var httpResp *http.Response
		for retry := 0; retry < 3; retry++ {
			ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
			req, _ := http.NewRequestWithContext(ctx2, "POST", contentGuardURL+"/api/v1/tasks/callback", bytes.NewReader(body))
			req.Header.Set("X-Signature", signature)

			httpResp, err = http.DefaultClient.Do(req)
			cancel()
			if err == nil {
				break
			}
			if retry < 2 {
				wait := time.Duration(retry+1) * time.Second
				slog.Warn("回调失败，重试中", "worker", id, "taskID", task.ID, "retry", retry+1, "wait", wait, "error", err)
				time.Sleep(wait)
			}
		}

		if err != nil {
			slog.Error("回调失败(已重试3次)", "worker", id, "taskID", task.ID, "error", err)
			continue
		}

		slog.Info("回调成功", "worker", id, "taskID", task.ID, "statusCode", httpResp.StatusCode)
		httpResp.Body.Close()
	}
}
