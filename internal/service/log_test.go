package service

import (
	"context"
	"errors"
	"sync"
	"testing"

	"go.uber.org/zap"
)

// MockRepository is a fake database for testing purposes.
type MockRepository struct {
	mu        sync.Mutex
	logs      []string
	shouldErr bool
}

func (m *MockRepository) Insert(ctx context.Context, message string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldErr {
		return errors.New("db connection failure")
	}
	m.logs = append(m.logs, message)
	return nil
}

func TestLogService_ProcessSync(t *testing.T) {
	// 1. Setup
	logger := zap.NewNop() // No-Op logger (silent)
	mockRepo := &MockRepository{}
	service := NewLogService(logger, mockRepo, 10)

	// 2. Execution
	msg := "test log message"
	err := service.ProcessSync(context.Background(), msg)

	// 3. Assertion
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(mockRepo.logs) != 1 {
		t.Errorf("expected 1 log in repo, got %d", len(mockRepo.logs))
	}

	if mockRepo.logs[0] != msg {
		t.Errorf("expected log content '%s', got '%s'", msg, mockRepo.logs[0])
	}
}

func TestLogService_WorkerPool(t *testing.T) {
	// 1. Setup
	logger := zap.NewNop()
	mockRepo := &MockRepository{}
	service := NewLogService(logger, mockRepo, 10)

	// Start 1 worker
	service.StartWorkers(1)

	// 2. Queue multiple logs
	logCount := 5
	for i := 0; i < logCount; i++ {
		service.QueueLog("async message")
	}

	// 3. Shutdown (Wait for workers to finish)
	service.Shutdown()

	// 4. Assertion
	if len(mockRepo.logs) != logCount {
		t.Errorf("expected %d logs processed asynchronously, got %d", logCount, len(mockRepo.logs))
	}
}
