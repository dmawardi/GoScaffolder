package user_test

import (
	"fmt"
	"testing"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/user"
)

// Roles Tests

func TestAuthPolicyRepository_FindAllRoles(t *testing.T) {
	tests := []struct {
		name         string
		wantErr      bool
		minRoleCount int // Minimum expected roles from setup
	}{
		{
			name:         "find all roles",
			wantErr:      false,
			minRoleCount: 3, // admin, moderator, user from setup
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			roles, err := module.auth.FindAllRoles()
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if len(roles) < tt.minRoleCount {
					t.Errorf("Expected at least %d roles but got %d", tt.minRoleCount, len(roles))
				}
			}
		})
	}
}

func TestAuthPolicyRepository_CreateRole(t *testing.T) {
	// Setup: Create test user
	testUser, err := module.user.repository.Create(&user.User{
		Name:     "Create Role Test User",
		Email:    "createroletestuser@auth.com",
		Username: "createroletestuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		module.auth.DeleteRolesForUser(fmt.Sprintf("%d", testUser.ID))
		module.user.repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name          string
		userId        string
		roleToCreate  string
		wantErr       bool
		expectedError string
	}{
		{
			name:         "successful role creation",
			userId:       fmt.Sprintf("%d", testUser.ID),
			roleToCreate: "testrole_001",
			wantErr:      false,
		},
		{
			name:          "create role for non-existent user",
			userId:        "99999",
			roleToCreate:  "testrole_999",
			wantErr:       true,
			expectedError: "record not found",
		},
		{
			name:          "create duplicate role",
			userId:        fmt.Sprintf("%d", testUser.ID),
			roleToCreate:  "testrole_001",
			wantErr:       true,
			expectedError: "already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := module.auth.CreateRole(tt.userId, tt.roleToCreate)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if result == nil || !*result {
					t.Errorf("Expected successful role creation")
				}
			}
		})
	}
}

func TestAuthPolicyRepository_AssignUserRole(t *testing.T) {
	// Setup: Create test user
	testUser, err := module.user.repository.Create(&user.User{
		Name:     "Assign Role Test User",
		Email:    "assignroletestuser@example.com",
		Username: "assignroletestuser",
		Password: "hashedpassword123",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name          string
		userId        string
		roleToAssign  string
		wantErr       bool
		expectedError string
	}{
		{
			name:         "successful role assignment",
			userId:       fmt.Sprintf("%d", testUser.ID),
			roleToAssign: "admin", // Use existing role from default setup
			wantErr:      false,
		},
		{
			name:          "assign non-existent role",
			userId:        fmt.Sprintf("%d", testUser.ID),
			roleToAssign:  "nonexistentrole",
			wantErr:       true,
			expectedError: "not found",
		},
		{
			name:          "assign role to non-existent user",
			userId:        "99999",
			roleToAssign:  "admin",
			wantErr:       true,
			expectedError: "record not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := module.auth.AssignUserRole(tt.userId, tt.roleToAssign)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if result == nil || !*result {
					t.Errorf("Expected successful role assignment")
				}
			}
		})
	}
}

func TestAuthPolicyRepository_FindRoleByUserId(t *testing.T) {
	// Setup: Create test user and assign role
	testUser, err := module.user.service.Create(&user.CreateUser{
		Name:     "Find Role Test User",
		Email:    "findroletestuser@auth.com",
		Username: "findroletestuser",
		Password: "hashedpassword123",
		Role:     "moderator", // Assign role at creation for simplicity
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name          string
		userId        string
		wantErr       bool
		expectedError string
		expectedRole  string
	}{
		{
			name:         "find existing user role",
			userId:       fmt.Sprintf("%d", testUser.ID),
			wantErr:      false,
			expectedRole: "moderator",
		},
		{
			name:          "find role for non-existent user",
			userId:        "99999",
			wantErr:       true,
			expectedError: "no roles found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, err := module.auth.FindRoleByUserId(tt.userId)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if role != tt.expectedRole {
					t.Errorf("Expected role %s but got %s", tt.expectedRole, role)
				}
			}
		})
	}
}

func TestAuthPolicyRepository_DeleteRolesForUser(t *testing.T) {
	// Setup: Create test user and assign role
	testUser, err := module.user.service.Create(&user.CreateUser{
		Name:     "Delete Roles Test User",
		Email:    "deleterolestestuser@auth.com",
		Username: "deleterolestestuser",
		Password: "hashedpassword123",
		Role:     "user",
	})
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	t.Cleanup(func() {
		module.user.repository.BulkDelete([]int{int(testUser.ID)})
	})

	tests := []struct {
		name          string
		userId        string
		wantErr       bool
		expectedError string
	}{
		{
			name:    "successful delete user roles",
			userId:  fmt.Sprintf("%d", testUser.ID),
			wantErr: false,
		},
		{
			name:    "delete roles for non-existent user",
			userId:  "99999",
			wantErr: false, // Should not error for non-existent user
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := module.auth.DeleteRolesForUser(tt.userId)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if result == nil {
					t.Errorf("Expected non-nil result")
				}
			}
		})
	}
}

// Role Inheritance Tests

func TestAuthPolicyRepository_FindAllRoleInheritance(t *testing.T) {
	tests := []struct {
		name           string
		wantErr        bool
		minInheritance int
	}{
		{
			name:           "find all role inheritance",
			wantErr:        false,
			minInheritance: 0, // May or may not have inheritance
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inheritance, err := module.auth.FindAllRoleInheritance()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if inheritance == nil {
					t.Errorf("Expected non-nil inheritance slice")
				}
				if len(inheritance) < tt.minInheritance {
					t.Errorf("Expected at least %d inheritance entries but got %d", tt.minInheritance, len(inheritance))
				}
			}
		})
	}
}

func TestAuthPolicyRepository_CreateInheritance(t *testing.T) {
	// Clean up after test
	t.Cleanup(func() {
		// Cleanup after all subtests
		_ = module.auth.DeleteInheritance(auth.GRecord{
			Role:         "admin",
			InheritsFrom: "user",
		})
	})

	tests := []struct {
		name          string
		inherit       auth.GRecord
		wantErr       bool
		expectedError string
	}{
		{
			name: "successful inheritance creation",
			inherit: auth.GRecord{
				Role:         "admin",
				InheritsFrom: "user",
			},
			wantErr: false,
		},
		{
			name: "create duplicate inheritance",
			inherit: auth.GRecord{
				Role:         "admin",
				InheritsFrom: "user",
			},
			wantErr:       true,
			expectedError: "already exists",
		},
		{
			name: "create inheritance with non-existent role",
			inherit: auth.GRecord{
				Role:         "nonexistent",
				InheritsFrom: "admin",
			},
			wantErr:       true,
			expectedError: "not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.auth.CreateInheritance(tt.inherit)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestAuthPolicyRepository_DeleteInheritance(t *testing.T) {
	// Setup: Create inheritance first
	err := module.auth.CreateInheritance(auth.GRecord{
		Role:         "admin",
		InheritsFrom: "user",
	})
	// Don't fail if it already exists
	if err != nil {
		t.Fatalf("Failed to setup inheritance: %v", err)
	}
	// Clean up after test
	t.Cleanup(func() {
		// Cleanup after all subtests
		_ = module.auth.DeleteInheritance(auth.GRecord{
			Role:         "admin",
			InheritsFrom: "user",
		})
	})

	tests := []struct {
		name          string
		inherit       auth.GRecord
		wantErr       bool
		expectedError string
	}{
		{
			name: "successful inheritance deletion",
			inherit: auth.GRecord{
				Role:         "admin",
				InheritsFrom: "user",
			},
			wantErr: false,
		},
		{
			name: "delete non-existent inheritance",
			inherit: auth.GRecord{
				Role:         "nonexistent",
				InheritsFrom: "user",
			},
			wantErr:       true,
			expectedError: "does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.auth.DeleteInheritance(tt.inherit)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else {
					// check error message contains expected text
					if tt.expectedError != "" && !common.ContainsString(err.Error(), tt.expectedError) {
						t.Errorf("Expected error to contain '%s' but got: %v", tt.expectedError, err)
					}
				}

			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// Policies Tests

func TestAuthPolicyRepository_FindAll(t *testing.T) {
	tests := []struct {
		name        string
		wantErr     bool
		checkNonNil bool
	}{
		{
			name:        "find all policies",
			wantErr:     false,
			checkNonNil: true, // Policies might be empty or nil
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policies, err := module.auth.FindAll()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if tt.checkNonNil && policies == nil {
					t.Errorf("Expected non-nil policies slice")
				}
			}
		})
	}
}

func TestAuthPolicyRepository_CreatePolicy(t *testing.T) {
	t.Cleanup(func() {
		module.auth.Delete(auth.CasbinRule{
			V0: "role:admin",
			V1: "/api/zuba",
			V2: "create",
		})
	})
	tests := []struct {
		name          string
		policy        auth.CasbinRule
		wantErr       bool
		expectedError string
	}{
		{
			name: "successful policy creation",
			policy: auth.CasbinRule{
				V0: "role:admin",
				V1: "/api/zuba",
				V2: "create",
			},
			wantErr: false,
		},
		{
			name: "create duplicate policy",
			policy: auth.CasbinRule{
				V0: "role:admin",
				V1: "/api/zuba",
				V2: "create",
			},
			wantErr:       true,
			expectedError: "already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.auth.Create(tt.policy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestAuthPolicyRepository_DeletePolicy(t *testing.T) {
	// Setup: Create a policy first
	testPolicy := auth.CasbinRule{
		V0: "role:tester",
		V1: "/api/test",
		V2: "GET",
	}

	err := module.auth.Create(testPolicy)
	if err != nil {
		t.Fatalf("Failed to create test policy: %v", err)
	}

	tests := []struct {
		name          string
		policy        auth.CasbinRule
		wantErr       bool
		expectedError string
	}{
		{
			name:    "successful policy deletion",
			policy:  testPolicy,
			wantErr: false,
		},
		{
			name: "delete non-existent policy",
			policy: auth.CasbinRule{
				V0: "role:nonexistent",
				V1: "/api/nonexistent",
				V2: "DELETE",
			},
			wantErr:       true,
			expectedError: "does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.auth.Delete(tt.policy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestAuthPolicyRepository_UpdatePolicy(t *testing.T) {
	// Setup: Create a policy first
	oldPolicy := auth.CasbinRule{
		V0: "role:updater",
		V1: "/api/update",
		V2: "PUT",
	}

	err := module.auth.Create(oldPolicy)
	if err != nil {
		t.Fatalf("Failed to create test policy: %v", err)
	}

	// Define the new policy for update
	updatedPolicy := auth.CasbinRule{
		V0: "role:updater",
		V1: "/api/updatedrule",
		V2: "PATCH",
	}
	// Clean up after test
	t.Cleanup(func() {
		module.auth.Delete(updatedPolicy)
	})

	tests := []struct {
		name          string
		oldPolicy     auth.CasbinRule
		newPolicy     auth.CasbinRule
		wantErr       bool
		expectedError string
	}{
		{
			name:      "successful policy update",
			oldPolicy: oldPolicy,
			newPolicy: updatedPolicy,
			wantErr:   false,
		},
		{
			name: "update non-existent policy",
			oldPolicy: auth.CasbinRule{
				V0: "role:nonexistent",
				V1: "/api/nonexistent",
				V2: "GET",
			},
			newPolicy: auth.CasbinRule{
				V0: "role:nonexistent",
				V1: "/api/newpath",
				V2: "POST",
			},
			wantErr:       true,
			expectedError: "does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := module.auth.Update(tt.oldPolicy, tt.newPolicy)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}
