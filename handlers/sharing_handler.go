package handlers

import (
	"coral-remote-server/database"
	"coral-remote-server/models"
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SharingHandler handles project sharing-related HTTP requests
// This struct contains the database connection needed for sharing operations
type SharingHandler struct {
	db *database.DB
}

// NewSharingHandler creates a new SharingHandler instance
// This is a constructor function that initializes the handler with a database connection
func NewSharingHandler(db *database.DB) *SharingHandler {
	return &SharingHandler{db: db}
}

// ShareProjectRequest represents the request body for sharing a project with a user
// This struct defines the expected JSON structure when sharing a project
type ShareProjectRequest struct {
	UserID          int64  `json:"user_id" binding:"required"`                           // ID of the user to share with
	PermissionLevel string `json:"permission_level" binding:"required,oneof=read write"` // Permission level: "read" or "write"
}

// UpdatePermissionRequest represents the request body for updating user permissions
// This struct defines the expected JSON structure when updating permissions
type UpdatePermissionRequest struct {
	PermissionLevel string `json:"permission_level" binding:"required,oneof=read write"` // New permission level: "read" or "write"
}

// ShareProject handles sharing a project with another user
// @Summary Share project
// @Description Share a project with another user if you are the owner
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param request body ShareProjectRequest true "Share project request"
// @Success 201 {object} models.ProjectSharingResponse "Project shared successfully"
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id}/share [post]
// POST /api/projects/:id/share
// This endpoint requires authentication and the user must be the project owner
func (h *SharingHandler) ShareProject(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get the project ID from the URL parameters
	projectID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Check if the user is the owner of this project
	if !h.isProjectOwner(projectID, userID.(int64)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only project owners can share projects"})
		return
	}

	// Parse and validate the request body
	var req ShareProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate that the target user exists
	if !h.userExists(req.UserID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Prevent sharing with yourself
	if req.UserID == userID.(int64) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot share project with yourself"})
		return
	}

	// Check if the project is already shared with this user
	if h.isProjectSharedWithUser(projectID, req.UserID) {
		c.JSON(http.StatusConflict, gin.H{"error": "Project is already shared with this user"})
		return
	}

	// Add the sharing entry to the database
	query := `
		INSERT INTO project_users (project_id, user_id, permission_level)
		VALUES (?, ?, ?)
	`
	_, err = h.db.Exec(query, projectID, req.UserID, req.PermissionLevel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to share project"})
		return
	}

	// Get the user information for the response
	user, err := h.getUserByID(req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user information"})
		return
	}

	// Create the response
	response := models.ProjectUserResponse{
		UserID:          user.ID,
		Username:        user.Username,
		Email:           user.Email,
		PermissionLevel: req.PermissionLevel,
	}

	// Return success response
	c.JSON(http.StatusCreated, models.ProjectSharingResponse{
		Message: "Project shared successfully",
		User:    response,
	})
}

// UpdateProjectPermission handles updating a user's permission level for a project
// @Summary Update project permission
// @Description Update a user's permission level for a shared project if you are the owner
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param userId path int true "User ID"
// @Param request body UpdatePermissionRequest true "Update permission request"
// @Success 200 {object} models.ProjectSharingResponse "Permission updated successfully"
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id}/share/{userId} [put]
// PUT /api/projects/:id/share/:userId
// This endpoint requires authentication and the user must be the project owner
func (h *SharingHandler) UpdateProjectPermission(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get the project ID from the URL parameters
	projectID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Get the target user ID from the URL parameters
	targetUserID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Check if the user is the owner of this project
	if !h.isProjectOwner(projectID, userID.(int64)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only project owners can update permissions"})
		return
	}

	// Parse and validate the request body
	var req UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if the project is shared with this user
	if !h.isProjectSharedWithUser(projectID, targetUserID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project is not shared with this user"})
		return
	}

	// Update the permission level
	query := `
		UPDATE project_users
		SET permission_level = ?
		WHERE project_id = ? AND user_id = ?
	`
	result, err := h.db.Exec(query, req.PermissionLevel, projectID, targetUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update permission"})
		return
	}

	// Check if a row was actually updated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check update result"})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sharing relationship not found"})
		return
	}

	// Get the user information for the response
	user, err := h.getUserByID(targetUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user information"})
		return
	}

	// Create the response
	response := models.ProjectUserResponse{
		UserID:          user.ID,
		Username:        user.Username,
		Email:           user.Email,
		PermissionLevel: req.PermissionLevel,
	}

	// Return success response
	c.JSON(http.StatusOK, models.ProjectSharingResponse{
		Message: "Permission updated successfully",
		User:    response,
	})
}

// UnshareProject handles removing a user's access to a project
// @Summary Unshare project
// @Description Remove a user's access to a shared project if you are the owner
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param userId path int true "User ID"
// @Success 200 {object} models.MessageResponse "Project unshared successfully"
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id}/share/{userId} [delete]
// DELETE /api/projects/:id/share/:userId
// This endpoint requires authentication and the user must be the project owner
func (h *SharingHandler) UnshareProject(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get the project ID from the URL parameters
	projectID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Get the target user ID from the URL parameters
	targetUserID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Check if the user is the owner of this project
	if !h.isProjectOwner(projectID, userID.(int64)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only project owners can unshare projects"})
		return
	}

	// Remove the sharing entry from the database
	query := "DELETE FROM project_users WHERE project_id = ? AND user_id = ?"
	result, err := h.db.Exec(query, projectID, targetUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unshare project"})
		return
	}

	// Check if a row was actually deleted
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check deletion result"})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project is not shared with this user"})
		return
	}

	// Return success response
	c.JSON(http.StatusOK, models.MessageResponse{Message: "Project unshared successfully"})
}

// GetProjectShares handles getting all users with access to a project
// @Summary Get project shares
// @Description Get all users with access to a project if you have access to it
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {object} models.ProjectSharesResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id}/shares [get]
// GET /api/projects/:id/shares
// This endpoint requires authentication and the user must have access to the project
func (h *SharingHandler) GetProjectShares(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get the project ID from the URL parameters
	projectID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	// Check if the user has access to this project
	if !h.hasProjectAccess(projectID, userID.(int64)) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied to this project"})
		return
	}

	// Get all users with access to the project
	sharedUsers, err := h.getProjectSharedUsers(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve project shares"})
		return
	}

	// Return the list of shared users
	c.JSON(http.StatusOK, models.ProjectSharesResponse{
		ProjectID:   projectID,
		SharedUsers: sharedUsers,
	})
}

// SearchUsers handles searching for users to share projects with
// @Summary Search users
// @Description Search for users by username or email to share projects with. If no query is provided, returns all users.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param q query string false "Search query (optional)"
// @Success 200 {object} models.UserSearchResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /users/search [get]
// GET /api/users/search?q=query
// This endpoint requires authentication
func (h *SharingHandler) SearchUsers(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get the search query from the query parameters
	query := c.Query("q")

	var rows *sql.Rows
	var err error

	if query == "" {
		// If no query, return all users excluding the current user
		searchQuery := `
			SELECT id, username, email, created_at, updated_at
			FROM users
			WHERE id != ?
			ORDER BY username ASC
		`
		rows, err = h.db.Query(searchQuery, userID)
	} else {
		// Search for users by username or email (excluding the current user)
		searchQuery := `
			SELECT id, username, email, created_at, updated_at
			FROM users
			WHERE (username LIKE ? OR email LIKE ?) AND id != ?
			ORDER BY username ASC
			LIMIT 20
		`
		searchPattern := "%" + query + "%"
		rows, err = h.db.Query(searchQuery, searchPattern, searchPattern, userID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search users"})
		return
	}
	defer rows.Close()

	users := []models.UserResponse{}
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan user data"})
			return
		}
		users = append(users, *user.ToUserResponse())
	}

	// Return the search results
	c.JSON(http.StatusOK, models.UserSearchResponse{
		Query: query,
		Users: users,
	})
}

// Helper methods

// isProjectOwner checks if a user is the owner of a project
func (h *SharingHandler) isProjectOwner(projectID, userID int64) bool {
	query := "SELECT COUNT(*) FROM projects WHERE id = ? AND owner_id = ?"
	var count int
	err := h.db.QueryRow(query, projectID, userID).Scan(&count)
	return err == nil && count > 0
}

// hasProjectAccess checks if a user has access to a project (either as owner or shared user)
func (h *SharingHandler) hasProjectAccess(projectID, userID int64) bool {
	query := `
		SELECT COUNT(*) FROM projects p
		LEFT JOIN project_users pu ON p.id = pu.project_id
		WHERE p.id = ? AND (p.owner_id = ? OR pu.user_id = ?)
	`
	var count int
	err := h.db.QueryRow(query, projectID, userID, userID).Scan(&count)
	return err == nil && count > 0
}

// userExists checks if a user with the given ID exists
func (h *SharingHandler) userExists(userID int64) bool {
	query := "SELECT COUNT(*) FROM users WHERE id = ?"
	var count int
	err := h.db.QueryRow(query, userID).Scan(&count)
	return err == nil && count > 0
}

// isProjectSharedWithUser checks if a project is already shared with a specific user
func (h *SharingHandler) isProjectSharedWithUser(projectID, userID int64) bool {
	query := "SELECT COUNT(*) FROM project_users WHERE project_id = ? AND user_id = ?"
	var count int
	err := h.db.QueryRow(query, projectID, userID).Scan(&count)
	return err == nil && count > 0
}

// getUserByID retrieves a user by their ID
func (h *SharingHandler) getUserByID(userID int64) (*models.User, error) {
	query := "SELECT id, username, email, created_at, updated_at FROM users WHERE id = ?"
	var user models.User
	err := h.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// getProjectSharedUsers retrieves all users with access to a project
func (h *SharingHandler) getProjectSharedUsers(projectID int64) ([]models.ProjectUserResponse, error) {
	query := `
		SELECT u.id, u.username, u.email, pu.permission_level, pu.created_at
		FROM project_users pu
		JOIN users u ON pu.user_id = u.id
		WHERE pu.project_id = ?
		ORDER BY pu.created_at ASC
	`
	rows, err := h.db.Query(query, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sharedUsers := []models.ProjectUserResponse{}
	for rows.Next() {
		var user models.ProjectUserResponse
		err := rows.Scan(
			&user.UserID, &user.Username, &user.Email,
			&user.PermissionLevel, &user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		sharedUsers = append(sharedUsers, user)
	}

	return sharedUsers, nil
}
