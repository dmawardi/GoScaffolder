package user

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/silly/testProject/internal/auth"
	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/queue"
	"golang.org/x/crypto/bcrypt"
)

const (
	userCachePrefix = "user"
)

type UserService interface {
	//  CRUD
	FindAll(limit int, offset int, order string, conditions []common.QueryConditionParameters) (*common.BasicPaginatedResponse[UserWithRole], error)
	FindById(int) (*UserWithRole, error)
	FindByEmail(string) (*UserWithRole, error)
	Create(user *CreateUser) (*UserWithRole, error)
	Update(int, *UpdateUser) (*UserWithRole, error)
	Delete(int) error
	BulkDelete([]int) error

	// Helpers

	// Checks if the provided password matches the stored password for the user with the given ID
	CheckPasswordMatch(id int, password []byte) bool
	// Verifies user email in database
	VerifyEmailCode(token string) error
	// Login
	LoginUser(login *Login) (string, error)
	// Takes an email and if the email is found in the database, will reset the password and send an email to the user with the new password
	ResetPasswordAndSendEmail(email string) error
	// Sends verification email for user
	ResendVerificationEmail(id int) error
}

type userService struct {
	repo  UserRepository
	auth  AuthPolicyRepository
	queue *queue.Queue
}

// Builds a new service with injected repository. Includes email service
func NewUserService(repo UserRepository, auth AuthPolicyRepository, queueManager *queue.Queue) UserService {
	return &userService{repo: repo, auth: auth, queue: queueManager}
}

// Creates a user in the database
func (s *userService) Create(user *CreateUser) (*UserWithRole, error) {
	// Process role
	if user.Role != "" {
		// Check if role exists
		roles, err := s.auth.FindAllRoles()
		if err != nil {
			return nil, fmt.Errorf("failed creating user: %w", err)
		}
		// If role not found, return error
		if !common.ArrayContainsString(roles, user.Role) {
			return nil, errors.New("role not found")
		}
	} else {
		// Else set as default role
		user.Role = "user"
	}

	// Build hashed password from user password input
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt password: %w", err)
	}
	// Create a new user of type db User
	toCreate := User{
		Username: user.Username,
		Password: string(hashedPassword),
		Name:     user.Name,
		Email:    user.Email,
		Verified: user.Verified,
	}

	// Create above user in database
	created, err := s.repo.Create(&toCreate)
	if err != nil {
		return nil, err
	}

	// Generate verification code and set expiry and store in user update
	verificationUpdate, err := GenerateVerificationCodeAndSetExpiry()
	if err != nil {
		return nil, fmt.Errorf("failed to generate verification code: %w", err)
	}
	// Update user with verification code and expiry
	created, err = s.repo.Update(int(created.ID), verificationUpdate)
	if err != nil {
		return nil, fmt.Errorf("failed to set verification code: %w", err)
	}

	// Assign user role
	success, err := s.auth.AssignUserRole(fmt.Sprint(created.ID), user.Role)
	if err != nil {
		roles, _ := s.auth.FindAllRoles()
		return nil, fmt.Errorf("Roles: %+v\nfailed creating user with ID %d and role %s: %w", roles, created.ID, user.Role, err)
	}
	if !*success {
		return nil, fmt.Errorf("failed to assign role %s to user with ID %d: %w", user.Role, created.ID, err)
	}

	// Combine user and role data
	userToReturn := BuildUserWithRole(created, user.Role)

	return userToReturn, nil
}

// Find a list of users in the database
func (s *userService) FindAll(limit int, offset int, order string, conditions []common.QueryConditionParameters) (*common.BasicPaginatedResponse[UserWithRole], error) {
	// Query all users based on the received parameters
	users, err := s.repo.FindAll(limit, offset, order, conditions)
	if err != nil {
		return nil, err
	}

	// Init full users slice
	var fullUsers []UserWithRole
	// Iterate through users and attach role to complete the data
	for _, user := range *users.Data {
		// Get user role and attach to user
		fullUser, err := findRoleAndAttach(&user, s.auth)
		if err != nil {
			return nil, err
		}
		// Append to full users slice
		fullUsers = append(fullUsers, *fullUser)
	}

	return &common.BasicPaginatedResponse[UserWithRole]{Data: &fullUsers, Meta: users.Meta}, nil
}

// Find user in database by ID
func (s *userService) FindById(userId int) (*UserWithRole, error) {
	// Define a key with a naming convention
	cacheKey := fmt.Sprintf("%s:%d", userCachePrefix, userId)
	// Attempt to load the user from the cache first
	cachedUser, found := app.Cache.Load(cacheKey)
	if found {
		// If found and not expired, return the cached user
		return cachedUser.(*UserWithRole), nil
	}
	// Find user by id
	user, err := s.repo.FindById(userId)
	// If error detected
	if err != nil {
		return nil, err
	}

	// Get user role and attach to user
	fullUser, err := findRoleAndAttach(user, s.auth)
	if err != nil {
		return nil, err
	}

	// Cache the full user with a TTL before returning
	app.Cache.Store(cacheKey, fullUser)

	return fullUser, nil
}

// Find user in database by email
func (s *userService) FindByEmail(email string) (*UserWithRole, error) {
	user, err := s.repo.FindByEmail(email)
	// If error detected
	if err != nil {
		fmt.Printf("error found in Find by email: %v", err)
		return nil, err
	}
	// Get user role and attach to user
	fullUser, err := findRoleAndAttach(user, s.auth)
	if err != nil {
		return nil, err
	}

	// else
	return fullUser, nil
}

// Delete user in database
func (s *userService) Delete(id int) error {
	err := s.repo.Delete(id)
	// If error detected
	if err != nil {
		fmt.Println("error in deleting user: ", err)
		return err
	}

	// Delete all user roles
	success, err := s.auth.DeleteRolesForUser(fmt.Sprint(id))
	if err != nil {
		fmt.Printf("error in deleting user roles: %v\n", err)
		return err
	}
	if !*success {
		fmt.Printf("error in deleting user roles (no roles assigned?): %v", err)
		return err
	}

	// If all successful, delete user from cache
	// Define a key with a naming convention
	cacheKey := fmt.Sprintf("%s:%d", userCachePrefix, id)
	// Delete record in cache
	app.Cache.Delete(cacheKey)

	// else
	return nil
}

// Deletes multiple users in database
func (s *userService) BulkDelete(ids []int) error {
	err := s.repo.BulkDelete(ids)
	// If error detected
	if err != nil {
		fmt.Println("error in bulk deleting users: ", err)
		return err
	}
	// Iterate through ids and delete all user roles and cache records
	for _, id := range ids {
		// Define a key with a naming convention
		cacheKey := fmt.Sprintf("%s:%d", userCachePrefix, id)
		// Delete record in cache
		app.Cache.Delete(cacheKey)

		// Delete all user roles
		success, err := s.auth.DeleteRolesForUser(fmt.Sprint(id))
		if err != nil {
			fmt.Printf("error in deleting user roles: %v\n", err)
			return err
		}
		// If not successful in deletion
		if !*success {
			fmt.Printf("error in deleting user roles (no roles assigned?): %v\n", err)
			return err
		}
	}
	// else
	return nil
}

// Updates user in database
func (s *userService) Update(id int, user *UpdateUser) (*UserWithRole, error) {

	// Create db User type from incoming DTO
	toUpdate := &User{Name: user.Name, Username: user.Username, Email: user.Email, Verified: user.Verified}

	// If the user password is not empty
	if user.Password != "" {
		// Build hashed password from user password input
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt password: %w", err)
		}
		// Save in user update object
		toUpdate.Password = string(hashedPassword)
	}
	// Update using repo
	updated, err := s.repo.Update(id, toUpdate)
	if err != nil {
		return nil, err
	}

	// Assign user role (if role update found)
	if user.Role != "" {
		// Update user role in policy table
		success, err := s.auth.AssignUserRole(fmt.Sprint(updated.ID), user.Role)
		if err != nil {
			return nil, fmt.Errorf("failed assigning user role: %w", err)
		}
		if !*success {
			return nil, fmt.Errorf("failed assigning user role: %w", err)
		}
	}

	// Get user role and attach to user
	fullUser, err := findRoleAndAttach(updated, s.auth)
	if err != nil {
		return nil, err
	}

	// Cache the full user with a TTL before returning
	cacheKey := fmt.Sprintf("%s:%d", userCachePrefix, id)
	app.Cache.Store(cacheKey, fullUser, 10*time.Minute)

	return fullUser, nil
}

// Takes an email and if the email is found in the database, will reset the password and send an email to the user with the new password
func (s *userService) ResetPasswordAndSendEmail(userEmail string) error {
	// Check if user exists in db
	foundUser, err := s.repo.FindByEmail(userEmail)
	if err != nil {
		fmt.Println("error in resetting password. User not found: ", userEmail)
		return errors.New("email not found")
	}
	// Else
	// Generate random password
	randomPassword, err := common.GenerateRandomString(10)
	if err != nil {
		return err
	}
	// Update found user's password
	s.Update(int(foundUser.ID), &UpdateUser{Password: randomPassword})

	// Build data for template
	data := struct {
		Name        string
		NewPassword string
	}{
		Name:        foundUser.Name,
		NewPassword: randomPassword,
	}

	// Build HTML email template from file using injected data
	emailString, err := common.LoadTemplate(common.BuildPathFromWorkingDirectory("/templates/emails/password-reset.tmpl"), data)
	if err != nil {
		fmt.Printf("error in loading template: %v", err)
		return err
	}

	// Create payload containing details for email job
	payload := queue.EmailJobPayload{
		Recipient: foundUser.Email,
		Subject:   "Password Reset Request",
		Body:      emailString,
	}
	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	// Add job to queue
	err = s.queue.AddJob("email", string(payloadBytes))
	if err != nil {
		return errors.New("error adding job to queue")
	}

	// Return no error found
	return nil
}

func (s *userService) LoginUser(login *Login) (token string, err error) {
	// Init token string
	tokenString := ""

	// Find user by email
	found, err := s.FindByEmail(login.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// If user is found
	// Compare stored (hashed) password with input password
	err = bcrypt.CompareHashAndPassword([]byte(found.Password), []byte(login.Password))
	if err != nil {
		return "", errors.New("incorrect username/password")
	}

	// If match found provide the token string for the user
	if err == nil {
		fmt.Println("User logging in: ", found.Email)
		// Set login status to true
		tokenString, err = auth.GenerateJWT(int(found.ID), found.Email, found.Role)
		if err != nil {
			fmt.Println("Failed to create JWT")
		}
	}
	return tokenString, nil
}

func (s *userService) CheckPasswordMatch(id int, password []byte) bool {
	// Find user by id
	user, err := s.repo.FindById(id)
	if err != nil {
		fmt.Println("error in finding user: ", err)
		return false
	}

	// Compare stored (hashed) password with input password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), password)
	if err != nil {
		fmt.Println("error in comparing passwords: ", err)
		return false
	}
	// else
	return true
}

// Verifies user email in database
func (s *userService) VerifyEmailCode(token string) error {
	// Find user by token
	user, err := s.repo.FindByVerificationCode(token)
	if err != nil {
		return fmt.Errorf("invalid verification code")
	}

	// Is the verification code's expiry before now?
	if user.VerificationCodeExpiry.Before(time.Now()) {
		// If so, it's expired
		return fmt.Errorf("verification code expired")
	}

	// else
	// Update user
	toUpdate := &UpdateUser{Verified: true}

	// Update user in database
	_, err = s.Update(int(user.ID), toUpdate)
	if err != nil {
		return err
	}

	// Return no error found
	return nil
}

// Sends verification email for user
func (s *userService) ResendVerificationEmail(id int) error {
	// Find user by id
	user, err := s.repo.FindById(id)
	if err != nil {
		return errors.New("user not found")
	}
	// Generate verification code and set expiry and store in user update
	userUpdate, err := GenerateVerificationCodeAndSetExpiry()
	if err != nil {
		return err
	}

	// Update user in database
	_, err = s.repo.Update(int(user.ID), userUpdate)
	if err != nil {
		return err
	}

	// Build data for email template (SERVER_PORT prefixed with :)
	baseUrl := fmt.Sprintf("%s%s", os.Getenv("SERVER_BASE_URL"), os.Getenv("SERVER_PORT"))
	// Build URL for verification
	tokenUrl := template.URL("http://" + baseUrl + "/api/users/verify-email/" + user.VerificationCode)
	data := struct {
		Name     string
		TokenUrl template.URL
	}{
		Name:     user.Name,
		TokenUrl: tokenUrl,
	}

	// Build HTML email template from file using injected data
	emailString, err := common.LoadTemplate(common.BuildPathFromWorkingDirectory("/templates/emails/email-verification.tmpl"), data)
	if err != nil {
		fmt.Printf("error in loading template: %v", err)
		return err
	}

	// Create payload containing details for email job
	payload := queue.EmailJobPayload{
		Recipient: user.Email,
		Subject:   "Please Verify your Email",
		Body:      emailString,
	}
	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	// Add job to queue
	err = s.queue.AddJob("email", string(payloadBytes))
	if err != nil {
		return errors.New("error adding job to queue")
	}

	// Return no error found
	return nil
}

// Helper function to find user role and attach to user
func findRoleAndAttach(user *User, auth AuthPolicyRepository) (*UserWithRole, error) {
	fullUser := &UserWithRole{}
	// Get user role
	role, err := auth.FindRoleByUserId(fmt.Sprint(user.ID))
	// If no role found, return user without role
	if err != nil {
		// Give empty value for role
		fullUser = BuildUserWithRole(user, "")
		// Ignore error (no role found)
		return fullUser, nil
	}
	// Else
	fullUser = BuildUserWithRole(user, role)

	// else
	return fullUser, nil
}

// Builds new UserWithRole object from db user and
func BuildUserWithRole(user *User, role string) *UserWithRole {
	return &UserWithRole{
		ID:       user.ID,
		Username: user.Username,
		Password: user.Password,
		Name:     user.Name,
		Email:    user.Email,
		// Authorization
		Role: role,
		// Verification
		Verified:               user.Verified,
		VerificationCode:       user.VerificationCode,
		VerificationCodeExpiry: user.VerificationCodeExpiry,
		// Timestamps
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		DeletedAt: user.DeletedAt,
	}
}

// Generates a verification code and sets expiry and returns a user object with the values
func GenerateVerificationCodeAndSetExpiry() (*User, error) {
	userUpdate := &User{}
	// Generate token for verification
	tokenCode, err := common.GenerateRandomString(25)
	if err != nil {
		return nil, err
	}
	// Update user to be unverified
	verified := false
	userUpdate.Verified = verified
	// Set token code
	userUpdate.VerificationCode = tokenCode
	// Set verification code expiry to 12 hours from now
	userUpdate.VerificationCodeExpiry = time.Now().Add(12 * time.Hour)
	return userUpdate, nil
}
