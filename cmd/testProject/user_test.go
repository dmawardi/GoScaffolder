package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
)

func TestUserRoutes_FindAll(t *testing.T) {
	// Set up the test environment
	created1, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Dina",
		Email:    "dina@usere2e.com",
		Username: "Dina",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	created2, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Pedro",
		Email:    "pedro@usere2e.com",
		Username: "Pedro",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}
	created3, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Santiago",
		Email:    "santiago@usere2e.com",
		Username: "Santiago",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Store expected user details in a map for easy lookup by ID
	expectedUserDetails := map[uint]*user.UserWithRole{
		created1.ID: created1,
		created2.ID: created2,
		created3.ID: created3,
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(created1.ID), int(created2.ID), int(created3.ID)})
	})

	tests := []struct {
		name           string
		token          string
		expectedStatus int
	}{
		{name: "Find all users successfully", token: testUsers["admin"].token, expectedStatus: http.StatusOK},
		{name: "Unauthorized access with invalid token", token: "invalid", expectedStatus: http.StatusUnauthorized},
		{name: "Forbidden access with user token", token: testUsers["user"].token, expectedStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create new request recorder
			w := httptest.NewRecorder()

			// Build request with token for authentication
			req, err := http.NewRequest(http.MethodGet, "/api/users", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Authorization", "Bearer "+tt.token)

			testRouter.ServeHTTP(w, req)

			// Check the response status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			// If expected status is OK, check the response body for correct user details
			if tt.expectedStatus == http.StatusOK {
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

				// Iterate through response users and compare with expected users by ID
				for _, userBeingSearched := range responseUsers {
					// If the user ID from the response matches one of the created users, compare their fields
					if expectedUserDetails[userBeingSearched.ID] != nil {
						testutil.AssertFieldsEqual(t, userBeingSearched, *expectedUserDetails[userBeingSearched.ID], "FindAll", "Password", "VerificationCodeExpiry")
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
		})
	}

}

func TestUserRoutes_Find(t *testing.T) {
	// Create a test user
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Find Route Test User",
		Email:    "findroute@usere2e.com",
		Username: "findrouteuser",
		Role:     "user",
		Password: "testPassword",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name           string
		userID         uint
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{name: "Find user successfully", userID: testUser.ID, token: testUsers["admin"].token, expectedStatus: http.StatusOK, shouldFail: false},
		{name: "Find non-existent user", userID: 99999, token: testUsers["admin"].token, expectedStatus: http.StatusBadRequest, shouldFail: true},
		{name: "Unauthorized access", userID: testUser.ID, token: "invalid", expectedStatus: http.StatusUnauthorized, shouldFail: true},
		{name: "Forbidden access with user token", userID: testUser.ID, token: testUsers["user"].token, expectedStatus: http.StatusForbidden, shouldFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/users/%d", tt.userID), nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Authorization", "Bearer "+tt.token)

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *testUser, tt.name, "Password", "VerificationCodeExpiry")
			}
		})
	}
}

func TestUserRoutes_Create(t *testing.T) {
	tests := []struct {
		name           string
		createData     *user.CreateUser
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{
			name: "Create user successfully",
			createData: &user.CreateUser{
				Name:     "Create Test User",
				Email:    "create@route.com",
				Username: "createroute",
				Role:     "user",
				Password: "password123",
			},
			token:          testUsers["admin"].token,
			expectedStatus: http.StatusCreated,
			shouldFail:     false,
		},
		{
			name: "Create user with missing fields",
			createData: &user.CreateUser{
				Name:     "",
				Email:    "incomplete@route.com",
				Username: "",
				Role:     "user",
				Password: "password123",
			},
			token:          testUsers["admin"].token,
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
		{
			name: "Create user without admin token",
			createData: &user.CreateUser{
				Name:     "No Admin",
				Email:    "noadmin@route.com",
				Username: "noadmin",
				Role:     "user",
				Password: "password123",
			},
			token:          testUsers["user"].token,
			expectedStatus: http.StatusForbidden,
			shouldFail:     true,
		},
		{
			name: "Create user without token",
			createData: &user.CreateUser{
				Name:     "No Auth",
				Email:    "noauth@route.com",
				Username: "noauth",
				Role:     "user",
				Password: "password123",
			},
			token:          "invalid",
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.createData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tt.token)

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusCreated {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "User creation successful!" {
					t.Error("expected success message in response")
				}

				t.Cleanup(func() {
					foundUser, err := testModule.user.Service.FindByEmail(tt.createData.Email)
					if err == nil {
						testModule.user.Repository.BulkDelete([]int{int(foundUser.ID)})
					}
				})
			}
		})
	}
}

func TestUserRoutes_Update(t *testing.T) {
	// Create a test user to update
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Update Route Test User",
		Email:    "updateroute@usere2e.com",
		Username: "updaterouteuser",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name           string
		userID         uint
		updateData     *user.UpdateUser
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:   "Update user successfully",
			userID: testUser.ID,
			updateData: &user.UpdateUser{
				Name:     "Updated Name",
				Username: "updatedname",
				Email:    "updated@usere2e.com",
			},
			token:          testUsers["admin"].token,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:   "Update non-existent user",
			userID: 99999,
			updateData: &user.UpdateUser{
				Name: "Updated",
			},
			token:          testUsers["admin"].token,
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
		{
			name:   "Update without admin token",
			userID: testUser.ID,
			updateData: &user.UpdateUser{
				Name: "Unauthorized",
			},
			token:          testUsers["user"].token,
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

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPut, fmt.Sprintf("/api/users/%d", tt.userID), bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tt.token)

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *tt.updateData, tt.name, "Password", "Verified", "Role", "VerificationCodeExpiry")
			}
		})
	}
}

func TestUserRoutes_Delete(t *testing.T) {
	// Create a test user to delete
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Delete Route Test User",
		Email:    "deleteroute@usere2e.com",
		Username: "deleteroute",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	tests := []struct {
		name           string
		userID         uint
		token          string
		expectedStatus int
	}{
		{name: "Delete user successfully", userID: testUser.ID, token: testUsers["admin"].token, expectedStatus: http.StatusOK},
		{name: "Delete non-existent user", userID: 99999, token: testUsers["admin"].token, expectedStatus: http.StatusOK},
		{name: "Delete without admin token", userID: testUser.ID, token: testUsers["user"].token, expectedStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/users/%d", tt.userID), nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Authorization", "Bearer "+tt.token)

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK && tt.userID == testUser.ID {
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

func TestUserRoutes_Login(t *testing.T) {
	// Create a test user for login
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Login Route Test",
		Email:    "loginroute@usere2e.com",
		Username: "loginroutetest",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name           string
		loginData      *user.Login
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "Login successfully",
			loginData:      &user.Login{Email: "loginroute@usere2e.com", Password: "password123"},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "Login with wrong password",
			loginData:      &user.Login{Email: "loginroute@usere2e.com", Password: "wrongpass"},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name:           "Login with non-existent email",
			loginData:      &user.Login{Email: "nonexistent@test.com", Password: "password123"},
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

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPost, "/api/users/login", bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response user.LoginResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.Token == "" {
					t.Errorf("expected token in response, got %v", response.Token)
				}
			}
		})
	}
}

func TestUserRoutes_ResetPassword(t *testing.T) {
	// Create a test user
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Reset Password Route Test",
		Email:    "resetpasswordroute@usere2e.com",
		Username: "resetpasswordroute",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name           string
		resetData      *user.ResetPasswordAndEmailVerification
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:           "Reset password successfully",
			resetData:      &user.ResetPasswordAndEmailVerification{Email: "resetpasswordroute@usere2e.com"},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "Reset password with non-existent email",
			resetData:      &user.ResetPasswordAndEmailVerification{Email: "nonexistent@usere2e.com"},
			expectedStatus: http.StatusBadRequest,
			shouldFail:     true,
		},
		{
			name:           "Reset password with empty email",
			resetData:      &user.ResetPasswordAndEmailVerification{Email: ""},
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

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPost, "/api/users/forgot-password", bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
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

func TestUserRoutes_EmailVerification(t *testing.T) {
	// Create a test user with unverified email
	testUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Email Verification Route Test",
		Email:    "emailverificationroute@test.com",
		Username: "emailverificationroute",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(testUser.ID)})
	})

	// Get the verification code
	foundUser, err := testModule.user.Service.FindById(int(testUser.ID))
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
			name:           "Verify email successfully",
			token:          foundUser.VerificationCode,
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:           "Verify email with invalid token",
			token:          "invalidtoken123",
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/api/users/verify-email/%s", tt.token), nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Email verified successfully" {
					t.Error("expected success message in response")
				}
			}
		})
	}
}

func TestUserRoutes_GetMyUserDetails(t *testing.T) {
	tests := []struct {
		name           string
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{name: "Get my details successfully", token: testUsers["user"].token, expectedStatus: http.StatusOK, shouldFail: false},
		{name: "Get my details with invalid token", token: "invalid.token.here", expectedStatus: http.StatusUnauthorized, shouldFail: true},
		{name: "Get my details without token", token: "", expectedStatus: http.StatusUnauthorized, shouldFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodGet, "/api/me", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				// Validate user data is included in response
				if responseUser.ID == 0 {
					t.Error("expected user data in response")
				}
			}
		})
	}
}

func TestUserRoutes_UpdateMyProfile(t *testing.T) {
	tests := []struct {
		name           string
		token          string
		updateData     *user.UpdateUser
		expectedStatus int
		shouldFail     bool
	}{
		{
			name:  "Update my profile successfully",
			token: testUsers["user"].token,
			updateData: &user.UpdateUser{
				Name:     "Updated Profile Name",
				Username: "updatedprofilename",
				Email:    "updatedprofile@usere2e.com",
			},
			expectedStatus: http.StatusOK,
			shouldFail:     false,
		},
		{
			name:  "Update my profile with invalid token",
			token: "invalid.token.here",
			updateData: &user.UpdateUser{
				Name: "Updated Name",
			},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
		{
			name:           "Update my profile without token",
			token:          "",
			updateData:     &user.UpdateUser{Name: "Updated Name"},
			expectedStatus: http.StatusUnauthorized,
			shouldFail:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bodyBytes, err := json.Marshal(tt.updateData)
			if err != nil {
				t.Fatalf("failed to marshal request body: %v", err)
			}

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPut, "/api/me", bytes.NewReader(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}
			req.Header.Set("Content-Type", "application/json")

			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var responseUser user.UserWithRole
				if err := json.NewDecoder(w.Body).Decode(&responseUser); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				testutil.AssertFieldsEqual(t, responseUser, *tt.updateData, tt.name, "Password", "Verified", "VerificationCodeExpiry", "Role")
			}
		})
	}
}

func TestUserRoutes_ResendVerificationEmail(t *testing.T) {
	// Create unverified user
	unverifiedUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Resend Verification Route Test",
		Email:    "resendverificationroute@usere2e.com",
		Username: "resendverificationroute",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Create already verified user
	verifiedUser, err := testModule.user.Service.Create(&user.CreateUser{
		Name:     "Already Verified User",
		Email:    "alreadyverifiedroute@usere2e.com",
		Username: "alreadyverifiedroute",
		Role:     "user",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Manually verify the user
	testModule.user.Repository.Update(int(verifiedUser.ID), &user.User{Verified: true})

	t.Cleanup(func() {
		testModule.user.Repository.BulkDelete([]int{int(unverifiedUser.ID), int(verifiedUser.ID)})
	})

	// Generate tokens
	unverifiedToken, err := testModule.user.Service.LoginUser(&user.Login{
		Email:    unverifiedUser.Email,
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to generate unverified token: %v", err)
	}

	verifiedToken, err := testModule.user.Service.LoginUser(&user.Login{
		Email:    verifiedUser.Email,
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to generate verified token: %v", err)
	}

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		shouldFail     bool
	}{
		{name: "Resend verification email successfully", token: unverifiedToken, expectedStatus: http.StatusOK, shouldFail: false},
		{name: "Resend to already verified user", token: verifiedToken, expectedStatus: http.StatusConflict, shouldFail: true},
		{name: "Resend with invalid token", token: "invalid.token.here", expectedStatus: http.StatusForbidden, shouldFail: true},
		{name: "Resend without token", token: "", expectedStatus: http.StatusForbidden, shouldFail: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodPost, "/api/users/send-verification-email", nil)
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}

			testRouter.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if message, ok := response["message"]; !ok || message != "Verification request sent successfully" {
					t.Error("expected success message in response")
				}
			}
		})
	}
}
