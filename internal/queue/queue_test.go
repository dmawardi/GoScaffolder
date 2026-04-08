package queue_test

import (
	"testing"

	"github.com/silly/testProject/internal/queue"
	"github.com/silly/testProject/internal/testutil"
)

func TestNewQueueManager(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)
	if q == nil {
		t.Fatal("NewQueueManager() returned nil")
	}
}

func TestQueue_AddJob(t *testing.T) {
	err := queueManager.AddJob("email", `{"to":"user@example.com","subject":"Hello"}`)
	if err != nil {
		t.Fatalf("AddJob() error = %v; want nil", err)
	}

	// Verify job was added to database
	var count int64
	dbClient.Model(&queue.Job{}).Count(&count)
	if count != 1 {
		t.Errorf("job count = %d; want 1", count)
	}

	// Verify job details
	var job queue.Job
	dbClient.First(&job)
	if job.JobType != "email" {
		t.Errorf("JobType = %q; want %q", job.JobType, "email")
	}
	if job.Payload != `{"to":"user@example.com","subject":"Hello"}` {
		t.Errorf("Payload = %q; want %q", job.Payload, `{"to":"user@example.com","subject":"Hello"}`)
	}
	if job.Processed {
		t.Error("Processed = true; want false")
	}
}

func TestQueue_GetJob(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)

	// Add a job first
	err := q.AddJob("notification", `{"message":"Test"}`)
	if err != nil {
		t.Fatalf("AddJob() failed: %v", err)
	}

	// Get the job
	job, err := q.GetJob()
	if err != nil {
		t.Fatalf("GetJob() error = %v; want nil", err)
	}

	if job == nil {
		t.Fatal("GetJob() returned nil job")
	}
	if job.JobType != "notification" {
		t.Errorf("JobType = %q; want %q", job.JobType, "notification")
	}
	if job.Processed {
		t.Error("Processed = true; want false")
	}
}

func TestQueue_GetJob_NoUnprocessedJobs(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)

	// Try to get a job when queue is empty
	job, err := q.GetJob()
	if err == nil {
		t.Fatal("GetJob() error = nil; want error when no jobs available")
	}
	if job != nil {
		t.Error("GetJob() returned non-nil job when queue is empty")
	}
}

func TestQueue_MarkJobAsProcessed(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)

	// Add a job
	err := q.AddJob("report", `{"type":"monthly"}`)
	if err != nil {
		t.Fatalf("AddJob() failed: %v", err)
	}

	// Get the job
	job, err := q.GetJob()
	if err != nil {
		t.Fatalf("GetJob() failed: %v", err)
	}

	// Mark as processed
	err = q.MarkJobAsProcessed(job)
	if err != nil {
		t.Fatalf("MarkJobAsProcessed() error = %v; want nil", err)
	}

	// Verify job is marked as processed in database
	var updatedJob queue.Job
	db.First(&updatedJob, job.ID)
	if !updatedJob.Processed {
		t.Error("Processed = false; want true after marking as processed")
	}
	if updatedJob.Status != "processed" {
		t.Errorf("Status = %q; want %q", updatedJob.Status, "processed")
	}
}

func TestQueue_GetJob_IgnoresProcessedJobs(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)

	// Add two jobs
	q.AddJob("job1", "payload1")
	q.AddJob("job2", "payload2")

	// Get and mark first job as processed
	job1, _ := q.GetJob()
	q.MarkJobAsProcessed(job1)

	// Get next job - should be job2
	job2, err := q.GetJob()
	if err != nil {
		t.Fatalf("GetJob() failed: %v", err)
	}
	if job2.Payload != "payload2" {
		t.Errorf("GetJob() returned job with payload %q; want %q", job2.Payload, "payload2")
	}
}

func TestQueue_AddJob_ConcurrentAccess(t *testing.T) {
	db := testutil.SetupTestDB(&queue.Job{})
	q := queue.NewQueueManager(db)

	// Add jobs concurrently
	jobCount := 10
	done := make(chan bool, jobCount)

	for i := 0; i < jobCount; i++ {
		go func(id int) {
			err := q.AddJob("concurrent", "payload")
			if err != nil {
				t.Errorf("AddJob() error = %v", err)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < jobCount; i++ {
		<-done
	}

	// Verify all jobs were added
	var count int64
	db.Model(&queue.Job{}).Count(&count)
	if count != int64(jobCount) {
		t.Errorf("job count = %d; want %d", count, jobCount)
	}
}
