package handlers

import (
	"coral-remote-server/auth"
	"coral-remote-server/database"
	"coral-remote-server/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests
// This struct contains the database connection needed for user operations
type UserHandler struct {
	db *database.DB
}

// NewUserHandler creates a new UserHandler instance
// This is a constructor function that initializes the handler with a database connection
func NewUserHandler(db *database.DB) *UserHandler {
	return &UserHandler{db: db}
}

// RegisterRequest represents the request body for user registration
// This struct defines the expected JSON structure when creating a new user
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"` // Username must be 3-50 characters
	Email    string `json:"email" binding:"required,email"`           // Must be a valid email format
	Password string `json:"password" binding:"required,min=6"`        // Password must be at least 6 characters
}

// LoginRequest represents the request body for user login
// This struct defines the expected JSON structure when authenticating a user
type LoginRequest struct {
	Username string `json:"username" binding:"required"` // Username or email can be used
	Password string `json:"password" binding:"required"` // Plain text password
}

// LoginResponse represents the response body for successful login
// This contains the JWT token and user information
type LoginResponse struct {
	Token string               `json:"token"` // JWT token for authentication
	User  *models.UserResponse `json:"user"`  // User information (without sensitive data
}

// Register handles user registration
// @Summary Register a new user
// @Description Register a new user account
// @Tags users
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "User registration request"
// @Success 201 {object} LoginResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/register [post]
// POST /api/users/register
func (h *UserHandler) Register(c *gin.Context) {
	// Parse and validate the request body
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hash the password before storing it in the database
	// Never store plain text passwords!
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Insert the new user into the database
	query := `
		INSERT INTO users (username, email, password_hash)
		VALUES (?, ?, ?)
	`
	result, err := h.db.Exec(query, req.Username, req.Email, hashedPassword)
	if err != nil {
		// Check if the error is due to a duplicate username or email
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			if strings.Contains(err.Error(), "username") {
				c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
			} else {
				c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
			}
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// Get the ID of the newly created user
	userID, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user ID"})
		return
	}

	// Create a user object for the response
	user := &models.User{
		ID:       userID,
		Username: req.Username,
		Email:    req.Email,
	}

	// Generate a JWT token for the new user
	token, err := auth.GenerateToken(userID, req.Username, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Return the token and user information
	c.JSON(http.StatusCreated, LoginResponse{
		Token: token,
		User:  user.ToUserResponse(),
	})
}

// Login handles user authentication
// @Summary Login user
// @Description Authenticate user and return JWT token
// @Tags users
// @Accept json
// @Produce json
// @Param request body LoginRequest true "User login request"
// @Success 200 {object} LoginResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/login [post]
// POST /api/users/login
func (h *UserHandler) Login(c *gin.Context) {
	// Parse and validate the request body
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Query the database to find the user
	// We allow login with either username or email
	var user models.User
	query := `
		SELECT id, username, email, password_hash, created_at, updated_at
		FROM users
		WHERE username = ? OR email = ?
	`
	err := h.db.QueryRow(query, req.Username, req.Username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Verify the password
	if err := auth.CheckPassword(req.Password, user.PasswordHash); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Generate a JWT token for the authenticated user
	token, err := auth.GenerateToken(user.ID, user.Username, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	// Return the token and user information
	c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  user.ToUserResponse(),
	})
}

// GetProfile handles getting the current user's profile
// @Summary Get user profile
// @Description Get the current authenticated user's profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.UserResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/profile [get]
// GET /api/users/profile
// This endpoint requires authentication
func (h *UserHandler) GetProfile(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Query the database for the user's information
	var user models.User
	query := `
		SELECT id, username, email, password_hash, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	err := h.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Return the user information (password hash is automatically excluded from JSON)
	c.JSON(http.StatusOK, user.ToUserResponse())
}

// UpdateProfile handles updating the current user's profile
// @Summary Update user profile
// @Description Update the current authenticated user's profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body map[string]string true "Profile update request"
// @Success 200 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/profile [put]
// PUT /api/users/profile
// This endpoint requires authentication
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse and validate the request body
	var req struct {
		Username string `json:"username" binding:"omitempty,min=3,max=50"`
		Email    string `json:"email" binding:"omitempty,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build the update query dynamically based on provided fields
	updates := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Username != "" {
		updates = append(updates, "username = ?")
		args = append(args, req.Username)
		argIndex++
	}

	if req.Email != "" {
		updates = append(updates, "email = ?")
		args = append(args, req.Email)
		argIndex++
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	// Add the updated_at timestamp and user ID to the query
	updates = append(updates, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, userID)

	// Execute the update query
	query := "UPDATE users SET " + strings.Join(updates, ", ") + " WHERE id = ?"
	_, err := h.db.Exec(query, args...)
	if err != nil {
		// Check if the error is due to a duplicate username or email
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			if strings.Contains(err.Error(), "username") {
				c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
			} else {
				c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
			}
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	// Get the updated user information
	var user models.User
	query = `
		SELECT id, username, email, password_hash, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	err = h.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated profile"})
		return
	}

	// Return the updated user information
	c.JSON(http.StatusOK, user.ToUserResponse())
}
