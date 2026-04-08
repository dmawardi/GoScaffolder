package user_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/cache"
	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/config"
	"github.com/silly/testProject/internal/queue"
	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
	"github.com/gin-gonic/gin"
)

const (
	userCachePrefix = "user"
)

var module = &testModule{}

type userModule struct {
	repository user.UserRepository
	service    user.UserService
	controller user.UserController
}

type testModule struct {
	user userModule
	auth user.AuthPolicyRepository
}

var app config.AppConfig

// Slice of state setters for each module
var stateFuncs = []testutil.StateFunc{
	user.SetState,
	auth.SetState,
}

// Initial setup before running tests in package
func TestMain(m *testing.M) {

	fmt.Printf("Setting up test connection\n")
	// Set URL in app state
	app.BaseURL = common.BuildBaseUrl()

	// Setup DB
	dbClient := testutil.SetupTestDB(&user.User{}, &queue.Job{})
	// Set Gorm client
	app.DbClient = dbClient
	// Setup new cache
	app.Cache = &cache.CacheMap{}

	// Build enforcer
	enforcer, err := auth.EnforcerSetup(dbClient, true)
	if err != nil {
		fmt.Println("Error building enforcer")
	}
	// // Set enforcer in state
	app.Auth.Enforcer = enforcer.Enforcer
	app.Auth.Adapter = enforcer.Adapter

	// Set app state
	testutil.SetAppState(&app, stateFuncs)

	// Create auth repository
	module.auth = user.NewAuthPolicyRepository(dbClient)
	// Create queue manager
	queueManager := queue.NewQueueManager(dbClient)

	// Create repository
	module.user.repository = user.NewUserRepository(dbClient)
	// Create service
	module.user.service = user.NewUserService(module.user.repository, module.auth, queueManager)
	// Create controller
	module.user.controller = user.NewUserController(module.user.service)

	// Run the tests
	exitCode := m.Run()
	// exit with the same exit code as the tests
	os.Exit(exitCode)
}

// Helper function to create a Gin test context with optional request
func createTestContext(method, url string, body io.Reader) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req, _ := http.NewRequest(method, url, body)
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	return c, w
}
