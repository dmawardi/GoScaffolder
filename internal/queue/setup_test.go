package queue_test

import (
	"os"
	"testing"

	"github.com/silly/testProject/internal/queue"
	"github.com/silly/testProject/internal/testutil"
	"gorm.io/gorm"
)

var dbClient = &gorm.DB{}
var queueManager *queue.Queue

// Initial setup before running tests in package
func TestMain(m *testing.M) {
	// Setup DB
	dbClient = testutil.SetupTestDB(&queue.Job{})

	queueManager = queue.NewQueueManager(dbClient)
	if queueManager == nil {
		panic("Failed to create QueueManager")
	}

	// Run the tests
	exitCode := m.Run()
	// exit with the same exit code as the tests
	os.Exit(exitCode)
}
