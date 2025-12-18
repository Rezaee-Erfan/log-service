package service

import (
	"context"
	"sync"

	"go.uber.org/zap"

	"github.com/Rezaee-Erfan/log-service/internal/repository"
)

// LogService handles business logic for log processing.
type LogService struct {
	logger    *zap.Logger
	repo      repository.LogRepository
	logQueue  chan string
	wg        sync.WaitGroup
	isRunning bool
}

// NewLogService initializes the service with a buffered channel.
func NewLogService(l *zap.Logger, r repository.LogRepository, bufferSize int) *LogService {
	return &LogService{
		logger:   l,
		repo:     r,
		logQueue: make(chan string, bufferSize),
	}
}

// StartWorkers spins up the configured number of background workers.
func (s *LogService) StartWorkers(count int) {
	for i := 0; i < count; i++ {
		s.wg.Add(1)
		go s.worker(i)
	}
	s.isRunning = true
}

func (s *LogService) worker(id int) {
	defer s.wg.Done()

	for msg := range s.logQueue {
		// Use a detached context for background processing
		if err := s.repo.Insert(context.Background(), msg); err != nil {
			s.logger.Error("worker failed to persist log",
				zap.Int("worker_id", id),
				zap.Error(err),
			)
		}
	}
}

// QueueLog accepts a message for asynchronous processing.
// It uses a buffered channel to handle throughput spikes.
func (s *LogService) QueueLog(msg string) {
	s.logQueue <- msg
}

// ProcessSync handles synchronous processing (useful for critical logs or gRPC).
func (s *LogService) ProcessSync(ctx context.Context, msg string) error {
	if err := s.repo.Insert(ctx, msg); err != nil {
		return err
	}
	s.logger.Info("processed sync log", zap.String("msg", msg))
	return nil
}

// Shutdown gracefully closes the queue and waits for workers to drain.
func (s *LogService) Shutdown() {
	close(s.logQueue)
	s.wg.Wait()
}
