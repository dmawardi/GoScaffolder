package user_test

import (
	"fmt"
	"testing"

	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/testutil"
	"github.com/silly/testProject/internal/user"
)

func TestUserRepository_Create(t *testing.T) {
	tests := []struct {
		name          string
		user          *user.User
		wantErr       bool
		expectedError error
	}{
		{
			name: "successful user creation with all fields",
			user: &user.User{
				Name:     "Test User",
				Email:    "test@example.com",
				Username: "testuser",
				Password: "hashedpassword123",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "successful user creation with minimal fields",
			user: &user.User{
				Email: "minimal@example.com",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "duplicate email constraint violation",
			user: &user.User{
				Email: "test@example.com",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("failed creating user: UNIQUE constraint failed: users.email"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created, err := module.user.repository.Create(tt.user)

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
				if err != nil {
					t.Errorf("Create() unexpected error: %v", err)
					return
				}
				// Assert that the created user is not nil and has related details
				testutil.AssertEqual(t, created, tt.user, tt.name)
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

func TestUserRepository_FindById(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "ralph@example.com",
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
			found, err := module.user.repository.FindById(tt.id)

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
				testutil.AssertEqual(t, found, created, tt.name)
			}
		})
	}
}

func TestUserRepository_FindByEmail(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "tracey@example.com",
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
			email:         "nonexistent@example.com",
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := module.user.repository.FindByEmail(tt.email)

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
				testutil.AssertEqual(t, found, created, tt.name)
			}
		})
	}
}

func TestUserRepository_FindByVerificationCode(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:             "Test User",
		Email:            "verification@example.com",
		Username:         "testuser",
		Password:         "hashedpassword123",
		VerificationCode: "testVerificationCode",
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
		code          string
		wantErr       bool
		expectedError error
	}{
		{
			name:          "find existing user by verification code",
			code:          created.VerificationCode,
			wantErr:       false,
			expectedError: nil,
		},
		{
			name:          "find non-existent verification code",
			code:          "invalid-code-123",
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := module.user.repository.FindByVerificationCode(tt.code)

			// If an error is expected, assert that it occurred.
			if tt.wantErr {
				// If no error found
				if err == nil {
					t.Errorf("FindByVerificationCode() expected error but got none")
				} else {
					// If an error is found
					// Check if the error message contains the expected substring
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("FindByVerificationCode() error mismatch: got %v, want %v", err, tt.expectedError)
					}
				}
				return

				// Else If no error is expected, assert that it did not occur.
			} else {
				if err != nil {
					t.Errorf("FindByVerificationCode() unexpected error: %v", err)
					return
				}
				// Assert that the created user is not nil and has related details
				if found == nil {
					t.Error("FindByVerificationCode() returned nil user")
					return
				}
				if found.VerificationCode != tt.code {
					t.Errorf("FindByVerificationCode() code mismatch: got %v, want %v", found.VerificationCode, tt.code)
				}
			}
		})
	}
}

func TestUserRepository_Update(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "update@example.com",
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
		updateData    *user.User
		wantErr       bool
		expectedError error
	}{
		{
			name: "successful update",
			id:   int(created.ID),
			updateData: &user.User{
				Name:     "Updated Name",
				Username: "updatedusername",
				Email:    "updated@example.com",
			},
			wantErr:       false,
			expectedError: nil,
		},
		{
			name: "update non-existent user",
			id:   99999,
			updateData: &user.User{
				Name: "Updated Name",
			},
			wantErr:       true,
			expectedError: fmt.Errorf("record not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated, err := module.user.repository.Update(tt.id, tt.updateData)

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
				if updated == nil {
					t.Error("Update() returned nil user")
					return
				}
				if updated.Name != tt.updateData.Name {
					t.Errorf("Update() name not updated: got %v, want %v", updated.Name, tt.updateData.Name)
				}
				if !updated.UpdatedAt.After(updated.CreatedAt) {
					t.Error("Update() UpdatedAt timestamp not properly set")
				}
			}
		})
	}
}

func TestUserRepository_Delete(t *testing.T) {
	// Create a test user first
	created, err := module.user.repository.Create(&user.User{
		Name:     "Test User",
		Email:    "delete@example.com",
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
			err := module.user.repository.Delete(tt.id)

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

func TestUserRepository_BulkDelete(t *testing.T) {
	// Create multiple test users
	user1, err := module.user.repository.Create(&user.User{
		Name:     "Test User 1",
		Email:    "bulkdelete1@example.com",
		Username: "testuser1",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 1: %v", err)
	}

	user2, err := module.user.repository.Create(&user.User{
		Name:     "Test User 2",
		Email:    "bulkdelete2@example.com",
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
			err := module.user.repository.BulkDelete(tt.ids)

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

func TestUserRepository_FindAll(t *testing.T) {
	// Create multiple test users
	user1, err := module.user.repository.Create(&user.User{
		Name:     "Test User 1",
		Email:    "findall1@example.com",
		Username: "testuser1",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 1: %v", err)
	}

	user2, err := module.user.repository.Create(&user.User{
		Name:     "Test User 2",
		Email:    "findall2@example.com",
		Username: "testuser2",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user 2: %v", err)
	}

	user3, err := module.user.repository.Create(&user.User{
		Name:     "Test User 3",
		Email:    "findall3@example.com",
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
				{Condition: "email = ?", Value: "findall3@example.com"},
			},
			wantErr:       false,
			expectedError: nil,
			wantCount:     1,
		},
		{
			name:          "find all users with limit no condition",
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
			result, err := module.user.repository.FindAll(tt.limit, tt.offset, tt.order, tt.conditions)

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
