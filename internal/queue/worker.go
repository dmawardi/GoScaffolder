package queue

import (
	"context"
	"errors"
	"log"
	"time"

	"gorm.io/gorm"
)

// WorkerConfig holds the configuration for a worker
type WorkerConfig struct {
	QueueName     string        // queue name to process
	Sleep         time.Duration // sleep duration when no jobs available
	MaxJobs       int           // max jobs to process (0 = unlimited)
	StopWhenEmpty bool          // stop when queue is empty
}

// Worker processes jobs from a queue
type Worker struct {
	queue  *Queue
	config WorkerConfig
	ctx    context.Context    // context for managing worker lifecycle
	cancel context.CancelFunc // function to cancel the context
	// Processors
	processors map[string]Processor
}

// NewWorker creates a new worker
func NewWorker(queueManager *Queue, config WorkerConfig, processors map[string]Processor) *Worker {
	// Set default values
	if config.Sleep == 0 {
		config.Sleep = 5 * time.Second
	}
	if config.QueueName == "" {
		config.QueueName = "default"
	}

	// Create context with cancel
	ctx, cancel := context.WithCancel(context.Background())

	return &Worker{
		queue:      queueManager,
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		processors: processors,
	}
}

// Start begins processing jobs
func (w *Worker) Start() {
	log.Printf("Worker started for queue: %s", w.config.QueueName)
	jobsProcessed := 0

	for {
		select {
		// If context is done, stop the worker
		case <-w.ctx.Done():
			log.Printf("Worker stopped for queue: %s (processed %d jobs)", w.config.QueueName, jobsProcessed)
			return
		default:
			// If max jobs reached, stop the worker
			if w.config.MaxJobs > 0 && jobsProcessed >= w.config.MaxJobs {
				log.Printf("Worker reached max jobs limit for queue: %s", w.config.QueueName)
				return
			}

			// Else, get next job
			job, err := w.queue.GetJob()
			if err != nil {
				// No job found (record not found) or other error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// If configured to stop when empty, exit the worker
					if w.config.StopWhenEmpty {
						log.Printf("No jobs available, stopping worker for queue: %s", w.config.QueueName)
						return
					}
					// Otherwise, sleep and check again
					time.Sleep(w.config.Sleep)
					continue
				}

				// If there's another error aside from "record not found", log it
				log.Printf("Worker: Error getting job: %v\n", err)
				// Sleep and continue
				time.Sleep(w.config.Sleep)
				continue
			}

			// Process the job
			// If there's an error processing the job, log it but continue processing other jobs
			if err := w.ProcessJob(job.JobType, job.Payload); err != nil {
				log.Printf("Error processing job %d: %v", job.ID, err)

			} else {
				// Mark the job as processed, and log any error but continue processing other jobs
				err := w.queue.MarkJobAsProcessed(job)
				if err != nil {
					log.Printf("Error marking job %d as processed: %v", job.ID, err)
				}
				// Increment the processed jobs count and log success
				jobsProcessed++
				log.Printf("Successfully processed job %d (type: %s)", job.ID, job.JobType)
			}
		}
	}
}

// Gracefully stops the worker
func (w *Worker) Stop() {
	w.cancel()
}

// ProcessJob processes a job based on its type
func (w *Worker) ProcessJob(jobType, payload string) error {
	switch jobType {
	case "email":
		if processor, ok := w.processors["email"]; ok {
			return processor.Process(payload)
		}
		return errors.New("email processor not found")
	default:
		return errors.New("unknown job type")
	}
}
