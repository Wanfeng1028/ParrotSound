package task

import (
	"log"

	"parrot-backend-go/internal/config"

	"github.com/hibiken/asynq"
)

// WorkerOptions 控制 Worker 监听哪些队列
type WorkerOptions struct {
	Queues map[string]int
}

// DubbingWorkerOptions dubbing-service 只消费配音队列
func DubbingWorkerOptions() WorkerOptions {
	return WorkerOptions{Queues: map[string]int{QueueDubbing: 8, QueueDefault: 1}}
}

// TeachingWorkerOptions 网关消费教学队列
func TeachingWorkerOptions() WorkerOptions {
	return WorkerOptions{Queues: map[string]int{QueueTeaching: 6, QueueDefault: 1}}
}

// StartWorker 启动 Asynq Worker（在后台 goroutine 中运行）
func StartWorker(redisURL string, concurrency int, handlers *Handlers) *asynq.Server {
	return StartWorkerWithOptions(redisURL, concurrency, handlers, WorkerOptions{
		Queues: map[string]int{
			QueueDubbing:  6,
			QueueTeaching: 3,
			QueueDefault:  1,
		},
	})
}

// StartWorkerWithOptions 按队列启动 Worker
func StartWorkerWithOptions(redisURL string, concurrency int, handlers *Handlers, opts WorkerOptions) *asynq.Server {
	if concurrency <= 0 {
		concurrency = 10
	}
	queues := opts.Queues
	if len(queues) == 0 {
		queues = map[string]int{QueueDefault: 6}
	}
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: config.RedisAddr(redisURL)},
		asynq.Config{
			Concurrency: concurrency,
			Queues:      queues,
		},
	)

	mux := asynq.NewServeMux()
	handlers.Register(mux)

	go func() {
		log.Printf("[Worker] Asynq worker 启动，并发数: %d queues=%v", concurrency, queues)
		if err := srv.Run(mux); err != nil {
			log.Printf("[Worker] 启动失败: %v", err)
		}
	}()

	return srv
}
