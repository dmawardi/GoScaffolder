package user

import (
	"time"

	"github.com/silly/testProject/internal/common"
	"gorm.io/gorm"
)

// DTO for Logging in
type Login struct {
	Email    string `json:"email" valid:"email,required"`
	Password string `json:"password" valid:"required"`
}

// Response for logging in (JWT Token)
type LoginResponse struct {
	Token string `json:"token"`
}

// DTO for changing password
type ChangePassword struct {
	CurrentPassword    string `json:"current_password" binding:"required,min=6,max=30"`
	NewPassword        string `json:"new_password" binding:"required,min=6,max=30"`
	ConfirmNewPassword string `json:"confirm_new_password" binding:"required,min=6,max=30"`
}

// Users
// Create User structure for Data transfer.
type CreateUser struct {
	Username string `json:"username" binding:"required,min=6,max=25"`
	Password string `json:"password" binding:"required,min=6,max=30"`
	Name     string `json:"name" binding:"required,min=6,max=80"`
	Email    string `json:"email" binding:"required,email"`
	Verified bool   `json:"verified,omitempty"`
	Role     string `json:"role,omitempty"`
}

// Update User structure for Data transfer.
type UpdateUser struct {
	Username string `json:"username,omitempty" binding:"omitempty,min=6,max=25"`
	Password string `json:"password,omitempty" binding:"omitempty,min=6,max=30"`
	Name     string `json:"name,omitempty" binding:"omitempty,min=6,max=80"`
	Email    string `json:"email,omitempty" binding:"omitempty,email"`
	Verified bool   `json:"verified,omitempty"`
	Role     string `json:"role,omitempty"`
}

type ResetPasswordAndEmailVerification struct {
	Email string `json:"email" binding:"required,email"`
}

type PaginatedUsers struct {
	Data *[]User               `json:"data"`
	Meta common.SchemaMetaData `json:"meta"`
}

type PaginatedUsersWithRole struct {
	Data *[]UserWithRole       `json:"data"`
	Meta common.SchemaMetaData `json:"meta"`
}

type UserWithRole struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time      `swaggertype:"string" json:"created_at,omitempty"`
	UpdatedAt time.Time      `swaggertype:"string" json:"updated_at,omitempty"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Name      string         `json:"name,omitempty"`
	Username  string         `json:"username,omitempty"`
	Email     string         `json:"email,omitempty"`
	Password  string         `json:"-"`
	Role      string         `json:"role,omitempty"`
	// Verification
	Verified               bool      `json:"verified,omitempty" gorm:"default:false"`
	VerificationCode       string    `json:"verification_code,omitempty" gorm:"default:null"`
	VerificationCodeExpiry time.Time `json:"verification_code_expiry,omitempty" gorm:"default:null"`
}
