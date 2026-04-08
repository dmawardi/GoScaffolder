package main

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/silly/testProject/internal/queue"
	"github.com/silly/testProject/internal/testutil"
)

// Mock email processor for testing
type mockProcessor struct {
	processedJobs []string
	mu            sync.Mutex
	shouldFail    bool
	processFunc   func(payload string) error
}

func (m *mockProcessor) Process(payload string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.shouldFail {
		return errors.New("mock processor error")
	}

	if m.processFunc != nil {
		if err := m.processFunc(payload); err != nil {
			return err
		}
	}

	m.processedJobs = append(m.processedJobs, payload)
	return nil
}

func (m *mockProcessor) getProcessedJobs() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string{}, m.processedJobs...)
}

func (m *mockProcessor) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.processedJobs = nil
	m.shouldFail = false
}

func TestWorkerWithNoJobs(t *testing.T) {
	// Setup test database with no jobs
	db := testutil.SetupTestDB(&queue.Job{})
	queueManager := queue.NewQueueManager(db)

	// Create mock processor
	mockProc := &mockProcessor{}
	processors := map[string]queue.Processor{
		"email": mockProc,
	}

	// Create worker config - stop when empty
	config := queue.WorkerConfig{
		QueueName:     "test",
		Sleep:         10 * time.Millisecond, // Very short sleep
		MaxJobs:       0,
		StopWhenEmpty: true, // Should make worker stop immediately
	}

	// Create worker
	worker := queue.NewWorker(queueManager, config, processors)

	// Start worker (should stop immediately since no jobs)
	start := time.Now()

	// Use a timeout to prevent hanging
	done := make(chan bool, 1)
	go func() {
		worker.Start()
		done <- true
	}()

	// Wait for worker to complete or timeout
	select {
	case <-done:
		elapsed := time.Since(start)
		// Should exit quickly since StopWhenEmpty is true
		if elapsed > 1*time.Second {
			t.Errorf("Worker took too long to stop with empty queue: %v", elapsed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Worker timed out - did not stop when StopWhenEmpty=true and no jobs available")
	}

	// Should have processed no jobs
	processedJobs := mockProc.getProcessedJobs()
	if len(processedJobs) != 0 {
		t.Errorf("Expected 0 processed jobs, got %d", len(processedJobs))
	}
}

func TestWorkerProcessSingleJob(t *testing.T) {
	// Setup test database
	db := testutil.SetupTestDB(&queue.Job{})
	queueManager := queue.NewQueueManager(db)

	// Create mock processor
	mockProc := &mockProcessor{}
	processors := map[string]queue.Processor{
		"email": mockProc,
	}

	// Create worker config for testing - stop after 1 job
	config := queue.WorkerConfig{
		QueueName:     "test",
		Sleep:         10 * time.Millisecond,
		MaxJobs:       1,
		StopWhenEmpty: true,
	}

	// Create worker
	worker := queue.NewWorker(queueManager, config, processors)

	// Add a job to the queue
	testPayload := `{"Recipient":"test@example.com","Subject":"Test","Body":"Hello World"}`
	err := queueManager.AddJob("email", testPayload)
	if err != nil {
		t.Fatalf("Failed to add job: %v", err)
	}

	// Start worker (will stop after processing 1 job)
	worker.Start()

	// Verify job was processed
	processedJobs := mockProc.getProcessedJobs()
	if len(processedJobs) != 1 {
		t.Errorf("Expected 1 processed job, got %d", len(processedJobs))
	}

	if len(processedJobs) > 0 && processedJobs[0] != testPayload {
		t.Errorf("Expected payload %q, got %q", testPayload, processedJobs[0])
	}

	// Verify job was marked as processed in database
	var job queue.Job
	err = db.First(&job).Error
	if err != nil {
		t.Fatalf("Failed to get job from database: %v", err)
	}

	if !job.Processed {
		t.Error("Job should be marked as processed")
	}
	if job.Status != "processed" {
		t.Errorf("Job status should be 'processed', got %q", job.Status)
	}
}
