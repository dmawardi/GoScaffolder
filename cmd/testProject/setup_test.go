package main

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/cache"
	"github.com/silly/testProject/internal/config"
	"github.com/silly/testProject/internal/middleware"
	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var testRouter *gin.Engine

var testModule = &moduleStack{}

var testApp config.AppConfig

type testUser struct {
	Email    string
	Username string
	Password string
	token    string
}

var testUsers = map[string]*testUser{
	"admin": {
		Email:    "admin@test.com",
		Username: "admin",
		Password: "adminpass",
	},
	"user": {
		Email:    "user@test.com",
		Username: "user",
		Password: "userpass",
	},
}

func TestMain(m *testing.M) {
	// Change to project root so BuildPathFromWorkingDirectory works correctly
	if err := os.Chdir("../.."); err != nil {
		fmt.Println("Error changing directory to project root:", err)
		os.Exit(1)
	}

	// Build context
	ctx := context.Background()
	// Set context in app config
	testApp.Ctx = ctx
	// Setup new cache
	testApp.Cache = &cache.CacheMap{}

	// Load env variables
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("Warning: could not load .env file:", err)
	}
	// Extract environment variables
	serverUrl := os.Getenv("SERVER_BASE_URL")
	portNumber := os.Getenv("SERVER_PORT")
	// If port number is empty, set to default
	if portNumber == "" {
		portNumber = ":8080"
	}

	// Get BASE URL from environment variables
	baseURL := fmt.Sprintf("%s%s", serverUrl, portNumber)
	// Set in app state
	testApp.BaseURL = baseURL

	// Create new gin router
	testRouter = setupTestRouter()

	// Establish DB connection
	testDbClient := testutil.SetupTestDB(modelsToMigrate...)
	// Set in state
	testApp.DbClient = testDbClient

	// Build enforcer
	enforcer, err := auth.EnforcerSetup(testDbClient, true)
	if err != nil {
		fmt.Println("Error building enforcer:", err)
		os.Exit(1)
	}
	// Set enforcer in state
	testApp.Auth = *enforcer

	// Set state in other packages
	setAppState(&testApp, stateFuncs)

	testModule = buildModule(&testApp)

	api := testRouter.Group("/api")
	// Register routes for user module
	user.RegisterRoutes(api, testModule.user.Controller)

	// Create test users and generate JWT tokens for them
	createTestUsers()

	// Run tests
	exitCode := m.Run()

	os.Exit(exitCode)
}

func setupTestRouter() *gin.Engine {
	// Create new gin router
	router := gin.New()

	// Setup static file serving
	router.Static("/static", "./static")
	// Add middleware to parse JSON requests
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CorsMiddleware())

	return router
}

// Create two test users in DB and generate JWT tokens for them to be used in testing
func createTestUsers() {
	adminUser, err := testModule.user.Service.Create(&user.CreateUser{
		Email:    testUsers["admin"].Email,
		Username: testUsers["admin"].Username,
		Password: testUsers["admin"].Password,
		Role:     "admin",
	})
	if err != nil {
		fmt.Println("Error creating admin user:", err)
		os.Exit(1)
	}

	normalUser, err := testModule.user.Service.Create(&user.CreateUser{
		Email:    testUsers["user"].Email,
		Username: testUsers["user"].Username,
		Password: testUsers["user"].Password,
		Role:     "user",
	})
	if err != nil {
		fmt.Println("Error creating user:", err)
		os.Exit(1)
	}
	// Generate JWT tokens for both users
	adminToken, err := testModule.user.Service.LoginUser(&user.Login{
		Email:    adminUser.Email,
		Password: testUsers["admin"].Password,
	})
	if err != nil {
		fmt.Println("Error logging in admin user:", err)
		os.Exit(1)
	}
	testUsers["admin"].token = adminToken

	userToken, err := testModule.user.Service.LoginUser(&user.Login{
		Email:    normalUser.Email,
		Password: testUsers["user"].Password,
	})
	if err != nil {
		fmt.Println("Error logging in user:", err)
		os.Exit(1)
	}
	testUsers["user"].token = userToken
}
