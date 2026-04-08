package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/silly/testProject/internal/db"
	"github.com/silly/testProject/internal/email"
	"github.com/silly/testProject/internal/queue"
	"github.com/joho/godotenv"
)

// Minimal models for worker (just jobs)
var modelsToMigrate = []interface{}{
	&queue.Job{},
}

func main() {
	// Load environment variables
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Unable to load environment variables. Error:", err)
	}

	// Setup database - minimal setup for worker
	dbClient := db.DbConnect(false, modelsToMigrate)

	// Create queue manager
	queueManager := queue.NewQueueManager(dbClient)

	// Create email service
	emailService := email.NewSMTPEmail()

	// Create email processor using existing mailProcessor from queue package
	processor := queue.NewMailProcessor(emailService)

	// Create processors map
	processors := map[string]queue.Processor{
		"email": processor,
	}

	// Create worker config
	config := queue.WorkerConfig{
		QueueName: "default",
		Sleep:     5 * time.Second,
		MaxJobs:   0, // unlimited
	}

	// Create worker
	worker := queue.NewWorker(queueManager, config, processors)

	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down worker...")
		worker.Stop()
	}()

	// Start worker
	log.Println("Starting worker...")
	worker.Start()
}
