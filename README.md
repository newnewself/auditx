# AuditX — AI 审核引擎

独立运行的 AI 自动审核服务。Worker Pool 并发调度 + DeepSeek 大模型审核 + 限流 + 缓存。

## 与 ContentGuard 联动

```
ContentGuard（业务接入层）→ Redis 队列 → AuditX（本服务）
                                              ↓
                                    Worker Pool 消费
                                         ↓
                                   DeepSeek AI 审核
                                         ↓
                                 HTTP 回调 ContentGuard
```

## 技术栈

- **并发**：Worker Pool（goroutine + channel）+ 令牌桶限流 + singleflight
- **AI**：DeepSeek Chat API + Prompt Engineering
- **缓存/队列**：Redis（List 队列 + KV 缓存）
- **数据库**：MySQL + GORM（查询任务详情）
- **可观测**：slog 结构化日志

## 快速开始

```bash
# 1. 设置环境变量
export DEEPSEEK_API_KEY="sk-your-key"

# 2. 启动 MySQL + Redis
docker compose -f ../go-project/docker-compose.yml up -d mysql redis

# 3. 编译运行
go build . && ./auditx
```

## 项目结构

```
├── main.go                    # 入口：Dispatcher + Worker Pool
├── internal/
│   ├── config/config.go       # 配置加载
│   └── model/
│       ├── reviewer.go        # Reviewer 接口（策略模式）
│       ├── text_reviewer.go   # 文本审核（DeepSeek）
│       ├── image_reviewer.go  # 图片审核（占位）
│       ├── deepseek.go        # DeepSeek API 客户端
│       ├── cache.go           # 缓存装饰器 + singleflight
│       ├── ratelimiter.go     # 令牌桶限流器
│       ├── task.go            # Task 数据模型
│       ├── db.go              # MySQL 连接
│       └── redis.go           # Redis 连接
├── config/
│   ├── config.yaml            # 本地配置
│   └── config.docker.yaml     # Docker 配置
└── go.mod
```

## 设计模式

| 模式 | 实现 |
|------|------|
| 策略模式 | Reviewer 接口，TextReviewer / ImageReviewer 可替换 |
| 装饰器模式 | CachedReviewer 包装任意 Reviewer，自动缓存 |
| 生产者-消费者 | Redis List + Channel 双层队列 |
| singleflight | 并发请求合并，防缓存击穿 |
