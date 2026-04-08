package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/silly/testProject/docs" // Generated docs
	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/cache"
	"github.com/silly/testProject/internal/config"
	"github.com/silly/testProject/internal/db"
	"github.com/silly/testProject/internal/middleware"
	"github.com/silly/testProject/internal/queue"
	"github.com/silly/testProject/internal/user"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var module = &moduleStack{}

var app config.AppConfig

// Models to migrate in database
var modelsToMigrate = []interface{}{
	&user.User{},
	&queue.Job{},
}

// @title           Go Template API
// @version         1.0
// @description     This is an API server for a Go web application template with modular architecture, including user management, authentication, and a job queue system.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/

// @securityDefinitions.apikey BearerToken
// @in header
// @name Authorization

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	// Build context
	ctx := context.Background()
	// Set context in app config
	app.Ctx = ctx
	// Setup new cache
	app.Cache = &cache.CacheMap{}

	// Load env variables
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Unable to load environment variables. Error:", err)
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
	app.BaseURL = baseURL

	// Create new gin router
	router := gin.Default()

	// Setup static file serving
	router.Static("/static", "./static")
	// Add middleware to parse JSON requests
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CorsMiddleware())

	// Establish DB connection
	dbClient := db.DbConnect(false, modelsToMigrate)
	// Set in state
	app.DbClient = dbClient

	// Build enforcer
	enforcer, err := auth.EnforcerSetup(dbClient, true)
	if err != nil {
		fmt.Println("Error building enforcer")
	}
	// Set enforcer in state
	app.Auth.Enforcer = enforcer.Enforcer
	app.Auth.Adapter = enforcer.Adapter

	// Set state in other packages
	setAppState(&app, stateFuncs)

	module = buildModule(&app)
	// use ginSwagger middleware to serve the API docs
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	api := router.Group("/api")
	// Register routes for user module
	user.RegisterRoutes(api, module.user.Controller)

	fmt.Printf("Starting application: http://%s%s\n", serverUrl, portNumber)

	// Server settings
	srv := &http.Server{
		Addr:    portNumber,
		Handler: router,
	}

	// Listen and serve using server settings above
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}

// STATE MANAGEMENT
//
// The state of the app is set using a series of state functions.
// StateFunc defines the type of function that can set state on App.
// ie. Any function that takes app as an argument and returns nothing.
type StateFunc func(*config.AppConfig)

// setAppState sets the state of the app using the provided StateFuncs.
func setAppState(app *config.AppConfig, funcs []StateFunc) {
	for _, fn := range funcs {
		fn(app)
	}
}

// Slice of state setters for each module
var stateFuncs = []StateFunc{
	user.SetState,
	auth.SetState,
}

type moduleStack struct {
	// Core
	user user.UserModule
	auth user.AuthPolicyRepository
	// Other modules
}

func buildModule(app *config.AppConfig) *moduleStack {
	module := &moduleStack{}
	// Create auth repository
	module.auth = user.NewAuthPolicyRepository(app.DbClient)
	// Create queue manager
	queueManager := queue.NewQueueManager(app.DbClient)

	// Create repository
	module.user = user.UserModule{}
	module.user.Repository = user.NewUserRepository(app.DbClient)
	// Create service
	module.user.Service = user.NewUserService(module.user.Repository, module.auth, queueManager)
	// Create controller
	module.user.Controller = user.NewUserController(module.user.Service)

	return module
}
