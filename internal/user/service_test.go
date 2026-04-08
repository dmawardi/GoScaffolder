package user_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
	"golang.org/x/crypto/bcrypt"
)

func TestUserService_Create(t *testing.T) {
	tests := []struct {
		name          string
		user          *user.CreateUser
		wantErr       bool
		expectedError error
	}{
		{
			name: "successful user creation with all fields",
			user: &user.CreateUser{
				Name:     "Test User",
				Email:    "test@service.com",
				Username: "testuser",
				Password: "hashedpassword123",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "successful user creation with minimal fields",
			user: &user.CreateUser{
				Email: "minimal@service.com",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "duplicate email constraint violation",
			user: &user.CreateUser{
				Email: "test@service.com",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("failed creating user: UNIQUE constraint failed: users.email"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created, err := module.user.service.Create(tt.user)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("Create() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("Create() error mismatch: got %+v, want %+v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				// If an error is found
				if err != nil {
					t.Errorf("Create() unexpected error: %v", err)
					return
				}
				// Assert that the created user is not nil and has related details
				testutil.AssertFieldsEqual(t, created, tt.user, tt.name, "Password", "Verified")
				// Make sure password is hashed
				if created.Password == tt.user.Password {
					t.Error("Create() expected password to be hashed, but it was not")
				}
				if created.VerificationCode == "" {
					t.Error("Create() expected verification code to be generated, got empty")
				}
			}
		})
	}
	// Cleanup: Delete test users after test completes
	t.Cleanup(func() {
		all, err := module.user.repository.FindAll(10, 0, "", []common.QueryConditionParameters{})
		if err != nil {
			t.Fatalf("Failed to fetch all users: %v", err)
		}
		var ids []int
		for _, u := range *all.Data {
			ids = append(ids, int(u.ID))
		}
		module.user.repository.BulkDelete(ids)
	})
}

func TestUserService_FindAll(t *testing.T) {
	// Create multiple test users
	user1, err := module.user.repository.Create(&user.User{
		Name:     "Test User 1",
		Email:    "findall1@service.com",
		Username: "testuser1",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 1: %v", err)
	}

	user2, err := module.user.repository.Create(&user.User{
		Name:     "Test User 2",
		Email:    "findall2@service.com",
		Username: "testuser2",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 2: %v", err)
	}

	user3, err := module.user.repository.Create(&user.User{
		Name:     "Test User 3",
		Email:    "findall3@service.com",
		Username: "testuser3",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 3: %v", err)
	}

	// Cleanup: Delete test users after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(user1.ID), int(user2.ID), int(user3.ID)})
	})

	tests := []struct {
		name          string
		limit         int
		offset        int
		order         string
		conditions    []common.QueryConditionParameters
		wantErr       bool
		expectedError error
		wantCount     int // Expected exact or minimum number of users
	}{
		{
			name:          "find all users with limit",
			limit:         2,
			offset:        0,
			order:         "created_at ASC",
			conditions:    []common.QueryConditionParameters{},
			wantErr:       false,
			expectedError: nil,
			wantCount:     2,
		},
		{
			name:          "find all users with offset",
			limit:         10,
			offset:        1,
			order:         "created_at ASC",
			conditions:    []common.QueryConditionParameters{},
			wantErr:       false,
			expectedError: nil,
			wantCount:     2, // Should have at least 2 remaining after offset
		},
		{
			name:   "find all users with condition",
			limit:  10,
			offset: 0,
			order:  "created_at ASC",
			conditions: []common.QueryConditionParameters{
				{Condition: "email = ?", Value: "findall3@service.com"},
			},
			wantErr:       false,
			expectedError: nil,
			wantCount:     1,
		},
		{
			name:          "find all users with higher limit no condition",
			limit:         3,
			offset:        0,
			order:         "created_at ASC",
			conditions:    []common.QueryConditionParameters{},
			wantErr:       false,
			expectedError: nil,
			wantCount:     3, // All test users with limit
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := module.user.service.FindAll(tt.limit, tt.offset, tt.order, tt.conditions)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("FindAll() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("FindAll() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("FindAll() unexpected error: %v", err)
					return
				}

				if result == nil {
					t.Error("FindAll() returned nil result")
					return
				}
				if result.Data == nil {
					t.Error("FindAll() returned nil data")
					return
				}

				actualCount := len(*result.Data)

				// For limited results, check exact count
				if tt.limit > 0 && actualCount != tt.wantCount {
					t.Errorf("FindAll() count mismatch: got %v, want %v", actualCount, tt.wantCount)
				}

				// For offset results, check minimum count
				if tt.offset > 0 && actualCount < tt.wantCount {
					t.Errorf("FindAll() insufficient results after offset: got %v, want at least %v", actualCount, tt.wantCount)
				}

				// Verify metadata is present
				if result.Meta.GetMetaData().Total_Records == 0 && tt.wantCount > 0 {
					t.Error("FindAll() metadata total is 0 when users exist")
				}
			}
		})
	}
}

func TestUserService_FindById(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "ralph@service.com",
		Username: "testuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		id            int
		wantErr       bool
		expectedError error
	}{
		// Find created user
		{
			name:          "find existing user",
			id:            int(created.ID),
			wantErr:       false,
			expectedError: nil,
		},
		// Find non-existent user
		{
			name:          "find non-existent user",
			id:            99999,
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := module.user.service.FindById(tt.id)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("FindById() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("FindById() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("FindById() unexpected error: %v", err)
					return
				}
				// Assert that the created user is not nil and has related details
				testutil.AssertFieldsEqual(t, found, created, tt.name)
			}
		})
	}
}

func TestUserService_FindByEmail(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "tracey@service.com",
		Username: "testuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		email         string
		wantErr       bool
		expectedError error
	}{
		// Find created user
		{
			name:          "find existing user",
			email:         created.Email,
			wantErr:       false,
			expectedError: nil,
		},
		// Find non-existent user
		{
			name:          "find non-existent user",
			email:         "nonexistent@service.com",
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := module.user.service.FindByEmail(tt.email)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("FindByEmail() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("FindByEmail() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("FindByEmail() unexpected error: %v", err)
					return
				}
				// Assert that the created user is not nil and has related details
				testutil.AssertFieldsEqual(t, found, created, tt.name, "Password", "Verified")
			}
		})
	}
}

func TestUserService_Update(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "update@service.com",
		Username: "testuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		id            int
		updateData    *user.UpdateUser
		wantErr       bool
		expectedError error
	}{
		{
			name: "successful update",
			id:   int(created.ID),
			updateData: &user.UpdateUser{
				Name:     "Updated Name",
				Username: "updatedusername",
				Email:    "updated@service.com",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "update non-existent user",
			id:   99999,
			updateData: &user.UpdateUser{
				Name: "Updated Name",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated, err := module.user.service.Update(tt.id, tt.updateData)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("Update() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("Update() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("Update() unexpected error: %v", err)
					return
				}
				// Assert that the updated user is not nil and has related details
				testutil.AssertFieldsEqual(t, updated, tt.updateData, tt.name, "Password", "Verified")
			}
		})
	}
}

func TestUserService_Delete(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "delete@service.com",
		Username: "testuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		id            int
		wantErr       bool
		expectedError error
	}{
		{
			name:          "successful delete",
			id:            int(created.ID),
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "delete non-existent user",
			id:            99999,
			wantErr:       false,
			expectedError: nil, // GORM doesn't return error for deleting non-existent records
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.user.service.Delete(tt.id)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("Delete() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("Delete() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("Delete() unexpected error: %v", err)
					return
				}

				// Verify the user is actually deleted (soft delete)
				if tt.id != 99999 {
					_, err := module.user.repository.FindById(tt.id)
					if err == nil {
						t.Error("Delete() user still exists after deletion")
					}
				}
			}
		})
	}
}

func TestUserService_BulkDelete(t *testing.T) {
	// Create multiple test users
	user1, err := module.user.repository.Create(&user.User{
		Name:     "Test User 1",
		Email:    "bulkdelete1@service.com",
		Username: "testuser1",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 1: %v", err)
	}

	user2, err := module.user.repository.Create(&user.User{
		Name:     "Test User 2",
		Email:    "bulkdelete2@service.com",
		Username: "testuser2",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 2: %v", err)
	}

	// Cleanup: Delete test users after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(user1.ID), int(user2.ID)})
	})

	tests := []struct {
		name          string
		ids           []int
		wantErr       bool
		expectedError error
	}{
		{
			name:          "successful bulk delete",
			ids:           []int{int(user1.ID), int(user2.ID)},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "bulk delete non-existent users",
			ids:           []int{99999, 99998},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "bulk delete empty slice",
			ids:           []int{},
			wantErr:       false,
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.user.service.BulkDelete(tt.ids)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("BulkDelete() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("BulkDelete() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("BulkDelete() unexpected error: %v", err)
					return
				}
			}
		})
	}
}

func TestUserService_Login(t *testing.T) {
	rawPassword := "password123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash test password: %v", err)
	}

	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "login@service.com",
		Username: "testuser",
		Password: string(hashedPassword),
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		login         *user.Login
		wantErr       bool
		expectedError error
	}{
		{
			name: "successful login",
			login: &user.Login{
				Email:    created.Email,
				Password: rawPassword,
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "login with incorrect password",
			login: &user.Login{
				Email:    created.Email,
				Password: "wrongpassword",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("incorrect username/password"),
		},
		{
			name: "login with non-existent email",
			login: &user.Login{
				Email:    "nonexistent@service.com",
				Password: "somepassword",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("invalid credentials"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := module.user.service.LoginUser(tt.login)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("LoginUser() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("LoginUser() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("Login() unexpected error: %v", err)
					return
				}
			}
		})
	}
}

func TestUserService_CheckPasswordMatch(t *testing.T) {
	rawPassword := "password123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("Failed to hash test password: %v", err)
	}

	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "checkpassword@service.com",
		Username: "checkpassworduser",
		Password: string(hashedPassword),
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name     string
		id       int
		password []byte
		match    bool
	}{
		{
			name:     "password matches",
			id:       int(created.ID),
			password: []byte(rawPassword),
			match:    true,
		},
		{
			name:     "password does not match",
			id:       int(created.ID),
			password: []byte("wrongpassword"),
			match:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := module.user.service.CheckPasswordMatch(tt.id, tt.password)
			if match != tt.match {
				t.Errorf("CheckPasswordMatch() mismatch: got %v, want %v", match, tt.match)
			}
		})
	}
}

func TestUserService_VerifyEmailCode(t *testing.T) {
	verificationCode := "verification123"

	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:                   "Test User",
		Email:                  "verifyemail@service.com",
		Username:               "verifyemailuser",
		Password:               "password123",
		VerificationCode:       verificationCode,
		VerificationCodeExpiry: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	expiredVerificationCode := "expiredverification123"
	// Create a test user with expired verification code
	expired, err := module.user.repository.Create(&user.User{
		Name:                   "Expired User",
		Email:                  "expired@service.com",
		Username:               "expireduser",
		Password:               "password123",
		VerificationCode:       expiredVerificationCode,
		VerificationCodeExpiry: time.Now().Add(-24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Failed to create expired test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID), int(expired.ID)})
	})

	tests := []struct {
		name          string
		token         string
		wantErr       bool
		expectedError error
	}{
		{
			name:          "successful email verification",
			token:         verificationCode,
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "invalid verification code",
			token:         "invalidcode",
			wantErr:       true,
			expectedError: fmt.Errorf("invalid verification code"),
		},
		{
			name:          "expired verification code",
			token:         expiredVerificationCode,
			wantErr:       true,
			expectedError: fmt.Errorf("verification code expired"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.user.service.VerifyEmailCode(tt.token)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("VerifyEmailCode() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("VerifyEmailCode() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("VerifyEmailCode() unexpected error: %v", err)
					return
				}
				// Verify the user's email is marked as verified
				verifiedUser, err := module.user.repository.FindById(int(created.ID))
				if err != nil {
					t.Errorf("VerifyEmailCode() failed to fetch user after verification: %v", err)
					return
				}
				if !verifiedUser.Verified {
					t.Error("VerifyEmailCode() expected user to be verified, but it was not")
				}
			}
		})
	}
}

func TestUserService_ResetPasswordAndSendEmail(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "resetpassword@service.com",
		Username: "resetpassworduser",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		email         string
		wantErr       bool
		expectedError error
	}{
		{
			name:          "successful password reset",
			email:         created.Email,
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "password reset with non-existent email",
			email:         "nonexistent@service.com",
			wantErr:       true,
			expectedError: fmt.Errorf("email not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.user.service.ResetPasswordAndSendEmail(tt.email)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("ResetPasswordAndSendEmail() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("ResetPasswordAndSendEmail() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("ResetPasswordAndSendEmail() unexpected error: %v", err)
					return
				}
			}
		})
	}
}

func TestUserService_ResendVerificationEmail(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "resendverification@service.com",
		Username: "resendverificationuser",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	// Cleanup: Delete test user after test completes
	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(created.ID)})
	})

	tests := []struct {
		name          string
		id            int
		wantErr       bool
		expectedError error
	}{
		{
			name:          "successful resend verification email",
			id:            int(created.ID),
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "resend verification email for non-existent user",
			id:            9999,
			wantErr:       true,
			expectedError: fmt.Errorf("user not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.user.service.ResendVerificationEmail(tt.id)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("ResendVerificationEmail() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("ResendVerificationEmail() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("ResendVerificationEmail() unexpected error: %v", err)
					return
				}
			}
		})
	}
}
