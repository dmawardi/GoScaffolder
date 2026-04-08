package user

import (
	"github.com/silly/testProject/internal/auth"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup, c UserController) {
	// /users
	users := rg.Group("/users")
	{
		// @tag.name Public Routes
		// @tag.description Unprotected routes
		users.POST("/login", c.Login)
		users.POST("/forgot-password", c.ResetPassword)
		users.GET("/verify-email/:token", c.EmailVerification)
		users.POST("/send-verification-email", c.ResendVerificationEmail)

		// @tag.name Protected Routes
		// @tag.description Routes that require authentication
		users.Use(auth.AuthenticateJWT())
		users.GET("", c.FindAll)
		users.GET("/:id", c.Find)
		users.POST("", c.Create)
		users.PUT("/:id", c.Update)
		users.DELETE("/:id", c.Delete)
	}

	// /me
	me := rg.Group("/me")
	{
		// @tag.name Protected Routes
		// @tag.description Routes that require authentication
		me.Use(auth.AuthenticateJWT())
		me.GET("", c.GetMyUserDetails)
		me.PUT("", c.UpdateMyProfile)
	}
}
