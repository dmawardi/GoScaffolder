package user_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
	"github.com/gin-gonic/gin"
)

func TestUserController_FindAll(t *testing.T) {
	// Set up the test environment
	created1, err := module.user.service.Create(&user.CreateUser{
		Name:     "Dina",
		Email:    "dina@controller.com",
		Username: "Dina",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	created2, err := module.user.service.Create(&user.CreateUser{
		Name:     "Pedro",
		Email:    "pedro@controller.com",
		Username: "Pedro",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	created3, err := module.user.service.Create(&user.CreateUser{
		Name:     "Santiago",
		Email:    "santiago@controller.com",
		Username: "Santiago",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created1.ID), int(created2.ID), int(created3.ID)})
	})

	// Create a test HTTP request and response recorder
	c, w := createTestContext("GET", "/users", nil)

	// Call the controller method directly
	module.user.controller.FindAll(c)

	// Check the response status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response body
	var responseData map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Verify response contains data field
	data, ok := responseData["data"]
	if !ok {
		t.Fatal("response missing 'data' field")
	}

	// Convert response data back to user structs for assertion
	var responseUsers []user.UserWithRole
	usersJSON, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("failed to marshal users data: %v", err)
	}
	if err := json.Unmarshal(usersJSON, &responseUsers); err != nil {
		t.Fatalf("failed to unmarshal to user structs: %v", err)
	}
	if len(responseUsers) < 3 {
		t.Errorf("Expected at least 3 users in response, got %d", len(responseUsers))
	}

	expectedUserDetails := map[uint]*user.UserWithRole{
		created1.ID: created1,
		created2.ID: created2,
		created3.ID: created3,
	}

	// Iterate through response users and compare with expected users by ID
	for _, userBeingSearched := range responseUsers {
		// If the user ID from the response matches one of the created users, compare their fields
		if expectedUserDetails[userBeingSearched.ID] != nil {
			testutil.AssertFieldsEqual(t, userBeingSearched, *expectedUserDetails[userBeingSearched.ID], "FindAll", "Password", "VerificationCodeExpiry")
		} else {
			t.Errorf("Unexpected user ID in response: %d", userBeingSearched.ID)
		}
	}

	// Verify pagination metadata if present
	if pagination, ok := responseData["pagination"]; ok {
		paginationMap, _ := pagination.(map[string]interface{})
		if totalRecords, ok := paginationMap["total_records"].(float64); ok {
			if totalRecords < 3 {
				t.Errorf("pagination total_records = %v; want >= 3", totalRecords)
			}
		}
	}

}

func TestUserController_Find(t *testing.T) {
	// Create a test user
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "Find Test User",
		Email:    "findtest@controller.com",
		Username: "findtestuser",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name           string
		id             uint
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "find existing user",
			id:             created.ID,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "find non-existent user",
			id:             99999,
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := createTestContext("GET", fmt.Sprintf("/users/%d", tt.id), nil)
			c.Params = append(c.Params, gin.Param{Key: "id", Value: fmt.Sprintf("%d", tt.id)})

			module.user.controller.Find(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *created, tt.name, "Password", "VerificationCodeExpiry", "Role")
			}
		})
	}
}

func TestUserController_Create(t *testing.T) {
	tests := []struct {
		name           string
		createData     *user.CreateUser
		expectedStatus int
		shouldFail     bool
	}{
		{
			name: "successful user creation",
			createData: &user.CreateUser{
				Name:     "New User",
				Email:    "newuser@controller.com",
				Username: "newuser",
				Role:     "user",
				Password: "password123",
			},
			expectedStatus: http.StatusCreated,
			shouldFail:     false,
		},
		{
			name: "create user with minimal fields",
			createData: &user.CreateUser{
				Email:    "minimal@controller.com",
				Password: "password123",
				Username: "minimal",
				Name:     "Minimal User",
			},
			expectedStatus: http.StatusCreated,
			shouldFail:     false,
		},
		{
			name: "create user with missing required fields",
			createData: &user.CreateUser{
				Email:    "",
				Password: "",
				Username: "",
				Name:     "",
			},
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.createData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			c, w := createTestContext("POST", "/users", strings.NewReader(string(bodyBytes)))

			module.user.controller.Create(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "User creation successful!" {
					t.Error("expected success message in response, instead got:", response)
				}
			}

			t.Cleanup(func() {
				foundUser, err := module.user.service.FindByEmail(tt.createData.Email)
				if err == nil {
					module.user.repository.BulkDelete([]int{int(foundUser.ID)})
				}
			})
		})
	}
}

func TestUserController_Update(t *testing.T) {
	// Create a test user to update
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "User To Update",
		Email:    "toupdate@controller.com",
		Username: "usertoupdate",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name           string
		id             uint
		updateData     *user.UpdateUser
		expectedStatus int
		shouldFail     bool
	}{
		{
			name: "successful user update",
			id:   created.ID,
			updateData: &user.UpdateUser{
				Name:     "Updated Name",
				Username: "updatedusername",
				Email:    "updated@controller.com",
			},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name: "update non-existent user",
			id:   99999,
			updateData: &user.UpdateUser{
				Name: "Updated Name",
			},
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.updateData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			c, w := createTestContext("PUT", fmt.Sprintf("/users/%d", tt.id), strings.NewReader(string(bodyBytes)))
			c.Params = append(c.Params, gin.Param{Key: "id", Value: fmt.Sprintf("%d", tt.id)})

			module.user.controller.Update(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *tt.updateData, tt.name, "Password", "Verified", "Role", "VerificationCodeExpiry") // Role is skipped as the default is set to "user" and not included in the update data
			}
		})
	}
}

func TestUserController_Delete(t *testing.T) {
	// Create test users for deletion
	created1, err := module.user.service.Create(&user.CreateUser{
		Name:     "User To Delete 1",
		Email:    "deleteme1@controller.com",
		Username: "deleteme1",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	tests := []struct {
		name           string
		id             uint
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "successful user deletion",
			id:             created1.ID,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "delete non-existent user",
			id:             99999,
			expectedStatus: http.StatusOK, // GORM doesn't error on deleting non-existent records
			shouldFail:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := createTestContext("DELETE", fmt.Sprintf("/users/%d", tt.id), nil)
			c.Params = append(c.Params, gin.Param{Key: "id", Value: fmt.Sprintf("%d", tt.id)})

			module.user.controller.Delete(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail && tt.id == created1.ID {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Deletion successful!" {
					t.Error("expected deletion success message in response")
				}
			}
		})
	}
}

func TestUserController_GetMyUserDetails(t *testing.T) {
	// Create a test user
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "My Details User",
		Email:    "mydetails@controller.com",
		Username: "mydetailsuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	// Generate a valid JWT token for the user
	tokenString, err := auth.GenerateJWT(int(created.ID), created.Email, created.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "get my user details with valid token",
			token:          tokenString,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "get my user details with invalid token",
			token:          "invalid.token.here",
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
		},
		{
			name:           "get my user details with no token",
			token:          "",
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := createTestContext("GET", "/me", nil)

			if tt.token != "" {
				c.Request.Header.Set("Authorization", "Bearer "+tt.token)
			}

			module.user.controller.GetMyUserDetails(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *created, tt.name, "Password", "VerificationCodeExpiry")
			}
		})
	}
}

func TestUserController_UpdateMyProfile(t *testing.T) {
	// Create a test user
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "My Profile User",
		Email:    "myprofile@controller.com",
		Username: "myprofileuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	// Generate a valid JWT token for the user
	tokenString, err := auth.GenerateJWT(int(created.ID), created.Email, created.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	tests := []struct {
		name           string
		token          string
		updateData     *user.UpdateUser
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:  "successful profile update",
			token: tokenString,
			updateData: &user.UpdateUser{
				Name:     "Updated Profile Name",
				Username: "updatedprofileusername",
				Email:    "updatedprofile@controller.com",
			},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:  "update profile with invalid token",
			token: "invalid.token.here",
			updateData: &user.UpdateUser{
				Name: "Updated Name",
			},
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
		},
		{
			name:           "update profile with no token",
			token:          "",
			updateData:     &user.UpdateUser{Name: "Updated Name"},
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.updateData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			c, w := createTestContext("PUT", "/me", strings.NewReader(string(bodyBytes)))

			if tt.token != "" {
				c.Request.Header.Set("Authorization", "Bearer "+tt.token)
			}

			module.user.controller.UpdateMyProfile(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *tt.updateData, tt.name, "Password", "Verified", "VerificationCodeExpiry", "Role")
			}
		})
	}
}

func TestUserController_Login(t *testing.T) {
	// Create a test user
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "Login Test User",
		Email:    "logintest@controller.com",
		Username: "logintestuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name           string
		loginData      *user.Login
		expectedStatus int
		shouldFail     bool
	}{
		{
			name: "successful login",
			loginData: &user.Login{
				Email:    "logintest@controller.com",
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name: "login with incorrect password",
			loginData: &user.Login{
				Email:    "logintest@controller.com",
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name: "login with non-existent email",
			loginData: &user.Login{
				Email:    "nonexistent@controller.com",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name: "login with empty password",
			loginData: &user.Login{
				Email:    "logintest@controller.com",
				Password: "",
			},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name: "login with empty email",
			loginData: &user.Login{
				Email:    "",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.loginData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			c, w := createTestContext("POST", "/users/login", strings.NewReader(string(bodyBytes)))

			module.user.controller.Login(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var response user.LoginResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.Token == "" {
					t.Error("expected token in response, got empty string")
				}
			}
		})
	}
}

func TestUserController_ResetPassword(t *testing.T) {
	// Create a test user
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "Reset Password Test User",
		Email:    "resetpassword@controller.com",
		Username: "resetpassworduser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name           string
		resetData      *user.ResetPasswordAndEmailVerification
		expectedStatus int
		shouldFail     bool
	}{
		{
			name: "successful password reset request",
			resetData: &user.ResetPasswordAndEmailVerification{
				Email: "resetpassword@controller.com",
			},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name: "password reset with non-existent email",
			resetData: &user.ResetPasswordAndEmailVerification{
				Email: "nonexistent@controller.com",
			},
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
		{
			name: "password reset with empty email",
			resetData: &user.ResetPasswordAndEmailVerification{
				Email: "",
			},
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.resetData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			c, w := createTestContext("POST", "/users/forgot-password", strings.NewReader(string(bodyBytes)))

			module.user.controller.ResetPassword(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Password reset request successful!" {
					t.Error("expected success message in response")
				}
			}
		})
	}
}

func TestUserController_EmailVerification(t *testing.T) {
	// Create a test user with unverified email
	created, err := module.user.service.Create(&user.CreateUser{
		Name:     "Email Verification Test User",
		Email:    "emailverification@controller.com",
		Username: "emailverificationuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	// Get the verification code
	foundUser, err := module.user.service.FindById(int(created.ID))
	if err != nil {
		t.Fatalf("Failed to find user: %v", err)
	}

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "successful email verification",
			token:          foundUser.VerificationCode,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "email verification with invalid token",
			token:          "invalidtoken123",
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name:           "email verification with empty token",
			token:          "",
			expectedStatus: http.StatusBadRequest, // Gin returns 400 for missing path params
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := fmt.Sprintf("/users/verify-email/%s", tt.token)
			c, w := createTestContext("GET", url, nil)
			// Set the token as a Gin param (mimics router behavior)
			c.Params = append(c.Params, gin.Param{Key: "token", Value: tt.token})

			module.user.controller.EmailVerification(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Email verified successfully" {
					t.Error("expected success message in response, got:", response)
				}

				// Verify user is now verified
				verifiedUser, err := module.user.service.FindById(int(created.ID))
				if err != nil {
					t.Fatalf("Failed to find user: %v", err)
				}
				if !verifiedUser.Verified {
					t.Errorf("expected user to be verified after email verification, but got: %+v", verifiedUser.Verified)
				}
			}
		})
	}
}

func TestUserController_ResendVerificationEmail(t *testing.T) {
	// Create a test user with unverified email
	unverifiedUser, err := module.user.service.Create(&user.CreateUser{
		Name:     "Resend Verification Test User",
		Email:    "resendverification@controller.com",
		Username: "resendverificationuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Create a verified user
	verifiedUser, err := module.user.service.Create(&user.CreateUser{
		Name:     "Already Verified User",
		Email:    "alreadyverified@controller.com",
		Username: "alreadyverifieduser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Manually verify the second user
	module.user.repository.Update(int(verifiedUser.ID), &user.User{Verified: true})

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(unverifiedUser.ID), int(verifiedUser.ID)})
	})

	// Generate tokens
	unverifiedToken, err := auth.GenerateJWT(int(unverifiedUser.ID), unverifiedUser.Email, unverifiedUser.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	verifiedToken, err := auth.GenerateJWT(int(verifiedUser.ID), verifiedUser.Email, verifiedUser.Role)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		shouldFail     bool
		errorMessage   string
	}{
		{
			name:           "successful verification email resend",
			token:          unverifiedToken,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "resend to already verified user",
			token:          verifiedToken,
			expectedStatus: http.StatusConflict,
			shouldFail:     true,
			errorMessage:   "Email already verified",
		},
		{
			name:           "resend with invalid token",
			token:          "invalid.token.here",
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
			errorMessage:   "Authentication Token not detected",
		},
		{
			name:           "resend with no token",
			token:          "",
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
			errorMessage:   "Authentication Token not detected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := createTestContext("POST", "/users/send-verification-email", nil)

			if tt.token != "" {
				c.Request.Header.Set("Authorization", "Bearer "+tt.token)
			}

			module.user.controller.ResendVerificationEmail(c)

			if w.Code != tt.expectedStatus {
				t.Errorf("status code = %d; want %d", w.Code, tt.expectedStatus)
			}

			if !tt.shouldFail {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Verification request sent successfully" {
					t.Error("expected success message in response")
				}
			} else if tt.errorMessage != "" {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if errMsg, ok := response["error"]; !ok || errMsg != tt.errorMessage {
					t.Errorf("expected error message %q, got %q", tt.errorMessage, errMsg)
				}
			}
		})
	}
}
