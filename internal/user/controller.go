package user

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/common"
	"github.com/gin-gonic/gin"
)

type UserController interface {
	FindAll(c *gin.Context)
	Find(c *gin.Context)
	Create(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
	// API/ME
	GetMyUserDetails(c *gin.Context)
	UpdateMyProfile(c *gin.Context)
	// Login
	Login(c *gin.Context)
	// Reset password
	ResetPassword(c *gin.Context)
	// Email Verification
	ResendVerificationEmail(c *gin.Context)
	EmailVerification(c *gin.Context)
}

type userController struct {
	service UserService
}

func NewUserController(service UserService) UserController {
	return &userController{service}
}

// Used to init the query params for easy extraction in controller
// Returns: map[string]string{"age": "int", "name": "string", "active": "bool"}
func UserConditionQueryParams() map[string]string {
	return map[string]string{
		"email":    "string",
		"name":     "string",
		"username": "string",
		"verified": "bool",
		"role":     "string",
	}
}

// API/USERS
// @Summary      Find a list of users
// @Description  Accepts limit, offset, order, search (added as non-case sensitive LIKE) and field names (eg. email=) query parameters to find a list of users. Search is applied to all string fields.
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        limit   query      int  true  "limit"
// @Param        offset   query      int  false  "offset"
// @Param        order   query      int  false  "order by eg. (asc) "id" (desc) "id_desc" )"
// @Param        search   query      string  false  "search (added to all string conditions as LIKE SQL search)"
// @Param        email query string false "email"
// @Param        name query string false "name"
// @Param        username query string false "username"
// @Param        verified query bool false "verified"
// @Param        role query string false "role"
// @Success      200 {object} user.PaginatedUsersWithRole
// @Failure      400 {string} string "Can't find users"
// @Failure      400 {string} string "Must include limit parameter with a max value of 50"
// @Failure      400 {string} string "Error extracting query params"
// @Router       /users [get]
// @Security BearerToken
func (c userController) FindAll(ctx *gin.Context) {
	// Grab basic query params set defaults as needed
	baseQueryParams, err := common.ExtractBasicFindAllQueryParams(ctx.Request)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Error extracting query params"})
		return
	}

	// Generate query params to extract
	queryParamsToExtract := UserConditionQueryParams()
	// Extract query params
	extractedConditionParams, err := common.ExtractSearchAndConditionParams(ctx.Request, queryParamsToExtract)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Error extracting query params"})
		return
	}

	// Query database for all users using query params
	found, err := c.service.FindAll(baseQueryParams.Limit, baseQueryParams.Offset, baseQueryParams.Order, extractedConditionParams)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Can't find users"})
		return
	}

	ctx.JSON(http.StatusOK, found)
}

// @Summary      Find User
// @Description  Find a user by ID
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200 {object} user.UserWithRole
// @Failure      400 {string} string "Can't find user with ID: {id}"
// @Router       /users/{id} [get]
// @Security BearerToken
func (c userController) Find(ctx *gin.Context) {
	// Grab URL parameter
	stringParameter := ctx.Param("id")
	// Convert to int
	idParameter, err := strconv.Atoi(stringParameter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	found, err := c.service.FindById(idParameter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Can't find user with ID: %v", idParameter)})
		return
	}

	ctx.JSON(http.StatusOK, found)
}

// @Summary      Create User
// @Description  Creates a new user
// @Tags         User
// @Accept       json
// @Produce      plain
// @Param        user body CreateUser true "New User"
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Success      201 {string} string "User creation successful!"
// @Failure      400 {string} string "User creation failed."
// @Router       /users [post]
func (c userController) Create(ctx *gin.Context) {
	// Init
	var toCreate CreateUser

	// Bind JSON and validate the incoming DTO
	if err := ctx.ShouldBindJSON(&toCreate); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Create user
	_, createErr := c.service.Create(&toCreate)
	if createErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "User creation failed."})
		return
	}

	// Return success response
	ctx.JSON(http.StatusCreated, gin.H{"message": "User creation successful!"})
}

// @Summary      Update User
// @Description  Updates an existing user
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        user body user.UpdateUser true "Update User"
// @Param        id   path      int  true  "User ID"
// @Success      200 {object} user.UserWithRole
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Failure      400 {string} string "Failed user update"
// @Failure      403 {string} string "Authentication Token not detected"
// @Router       /users/{id} [put]
// @Security BearerToken
func (c userController) Update(ctx *gin.Context) {
	// Grab URL parameter
	stringParameter := ctx.Param("id")
	// Convert to int
	idParameter, err := strconv.Atoi(stringParameter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// Bind JSON request and validate the incoming DTO
	var toUpdate UpdateUser
	if err := ctx.ShouldBindJSON(&toUpdate); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Update user
	updated, createErr := c.service.Update(idParameter, &toUpdate)
	if createErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Failed user update: %s", createErr)})
		return
	}

	ctx.JSON(http.StatusOK, updated)
}

// @Summary      Delete User
// @Description  Deletes an existing user
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200 {string} string "Deletion successful!"
// @Failure      400 {string} string "Failed user deletion"
// @Router       /users/{id} [delete]
// @Security BearerToken
func (c userController) Delete(ctx *gin.Context) {
	// Grab URL parameter
	stringParameter := ctx.Param("id")
	// Convert to int
	idParameter, err := strconv.Atoi(stringParameter)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// Attempt to delete user using id
	err = c.service.Delete(idParameter)
	// If error detected
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Failed user deletion"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Deletion successful!"})
}

// API/ME
//
// @Summary      Update my profile
// @Description  Updates the currently logged in user
// @Tags         My Profile
// @Accept       json
// @Produce      json
// @Param        user body user.UpdateUser true "Update User"
// @Success      200 {object} user.UserWithRole
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Failure      400 {string} string "Failed user update"
// @Failure      403 {string} string "Authentication Token not detected"
// @Failure      400 {string} string "Bad request"
// @Router       /me [put]
// @Security BearerToken
func (c userController) UpdateMyProfile(ctx *gin.Context) {
	// Bind JSON request body to struct
	var toUpdate UpdateUser
	if err := ctx.ShouldBindJSON(&toUpdate); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Bad request", "details": err.Error()})
		return
	}

	toUpdate.Role = "" // Prevent role from being updated

	// Extract the user's id from their authentication token
	tokenData, err := auth.ValidateAndParseToken(ctx.Request)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Authentication Token not detected"})
		return
	}
	// Convert to int
	userId, err := strconv.Atoi(tokenData.UserID)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Authentication Token not detected"})
		return
	}

	// Update user
	updated, createErr := c.service.Update(userId, &toUpdate)
	if createErr != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Failed user update: %s", createErr)})
		return
	}

	ctx.JSON(http.StatusOK, updated)
}

// @Summary      Get my user profile details
// @Description  Return my user details
// @Tags         My Profile
// @Accept       json
// @Produce      json
// @Success      200 {object} user.UserWithRole
// @Failure      400 {string} string "Can't find user details"
// @Failure      403 {string} string "Error parsing authentication token"
// @Router       /me [get]
// @Security BearerToken
func (c userController) GetMyUserDetails(ctx *gin.Context) {
	// Validate the token
	tokenData, err := auth.ValidateAndParseToken(ctx.Request)
	// If error detected
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Error parsing authentication token"})
		return
	}

	// Convert to int
	idParameter, err := strconv.Atoi(tokenData.UserID)
	// If error detected
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Error parsing authentication token"})
		return
	}

	// Find user by id from token
	found, err := c.service.FindById(idParameter)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Can't find user details"})
		return
	}

	ctx.JSON(http.StatusOK, found)
}

// Login
// Handler to login with existing user
// @Summary      Login
// @Description  Log in to user account
// @Tags         Login
// @Accept       json
// @Produce      json
// @Param        user body Login true "Login Form"
// @Success      200 {object} LoginResponse
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Failure      401 {string} string "Invalid Credentials"
// @Failure      405 {string} string "Method not supported"
// @Router       /users/login [post]
func (c userController) Login(ctx *gin.Context) {
	// Bind JSON request and validate the incoming DTO
	var login Login
	if err := ctx.ShouldBindJSON(&login); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Login user
	tokenString, err := c.service.LoginUser(&login)
	if err != nil {
		fmt.Printf("Error logging in: %s", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Credentials"})
		return
	}

	// Build login response
	var loginResponse = LoginResponse{Token: tokenString}
	ctx.JSON(http.StatusOK, loginResponse)
}

// Reset password
// Handler to reset password
// @Summary      Reset password
// @Description  Reset password
// @Tags         Login
// @Accept       json
// @Produce      json
// @Param        email body ResetPasswordAndEmailVerification true "Reset Password Form"
// @Success      200 {string} string "Password reset request successful!"
// @Failure      400 {string} string "Password reset request failed"
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Router       /users/forgot-password [post]
func (c userController) ResetPassword(ctx *gin.Context) {
	// Bind JSON request and validate the incoming DTO
	var resetPassword ResetPasswordAndEmailVerification
	if err := ctx.ShouldBindJSON(&resetPassword); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password reset request failed", "details": err.Error()})
		return
	}

	// Process password reset
	err := c.service.ResetPasswordAndSendEmail(resetPassword.Email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Password reset request failed"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Password reset request successful!"})
}

// Email Verification
// @Summary      Email Verification
// @Description  Email Verification
// @Tags         Login
// @Accept       json
// @Produce      json
// @Param		token path string true "Token"
// @Success      200 {string} string "Email verified successfully"
// @Failure      400 {string} string "Token is required"
// @Failure      401 {string} string "Invalid or expired token"
// @Router       /users/verify-email/{token} [get]
func (c userController) EmailVerification(ctx *gin.Context) {
	// Get token from URL parameter
	token := ctx.Param("token")
	if token == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Token is required"})
		return
	}

	// Call the service to verify the token
	err := c.service.VerifyEmailCode(token)
	if err != nil {
		fmt.Printf("Error verifying email: %s", err)
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Email verified successfully"})
}

// Send Verification Email
// @Summary      Send Verification Email
// @Description  Send Verification Email
// @Tags         Login
// @Accept       json
// @Produce      json
// @Success      200 {string} string "Email sent successfully"
// @Failure      401 {string} string "Invalid email"
// @Failure      401 {string} string "Email already verified"
// @Failure      400 {string} string "Verification request failed"
// @Failure      400 {object} common.ValidationError "Validation Errors"
// @Router       /users/send-verification-email [post]
// @Security BearerToken
func (c userController) ResendVerificationEmail(ctx *gin.Context) {
	tokenData, err := auth.ValidateAndParseToken(ctx.Request)
	if err != nil {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Authentication Token not detected"})
		return
	}

	// Find user by email from token
	found, err := c.service.FindByEmail(tokenData.Email)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email"})
		return
	}

	// If user is already verified
	if found.Verified {
		ctx.JSON(http.StatusConflict, gin.H{"error": "Email already verified"})
		return
	}

	// Call the service to resend a verification email for the associated user
	err = c.service.ResendVerificationEmail(int(found.ID))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Error sending verification email"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Verification request sent successfully"})
}
