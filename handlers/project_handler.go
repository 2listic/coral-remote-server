package handlers

import (
	"coral-remote-server/database"
	"coral-remote-server/models"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// ProjectHandler handles project-related HTTP requests
// This struct contains the database connection needed for project operations
type ProjectHandler struct {
	db *database.DB
}

// NewProjectHandler creates a new ProjectHandler instance
// This is a constructor function that initializes the handler with a database connection
func NewProjectHandler(db *database.DB) *ProjectHandler {
	return &ProjectHandler{db: db}
}

// CreateProjectRequest represents the request body for creating a new project
// This struct defines the expected JSON structure when creating a project
type CreateProjectRequest struct {
	Name        string          `json:"name" binding:"required,min=1,max=100"`                         // Project name is required and must be 1-100 characters
	Description string          `json:"description" binding:"max=500"`                                 // Optional description, max 500 characters
	Graph       json.RawMessage `json:"graph" swaggertype:"object,string" example:"nodes:[],edges:[]"` // Optional JSON graph data
}

// UpdateProjectRequest represents the request body for updating a project
// This struct defines the expected JSON structure when updating a project
type UpdateProjectRequest struct {
	Name        string          `json:"name" binding:"omitempty,min=1,max=100"`                        // Optional name update
	Description string          `json:"description" binding:"omitempty,max=500"`                       // Optional description update
	Graph       json.RawMessage `json:"graph" swaggertype:"object,string" example:"nodes:[],edges:[]"` // Optional JSON graph data update
}

// CreateProject handles creating a new project
// @Summary Create a new project
// @Description Create a new project for the authenticated user
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProjectRequest true "Project creation request"
// @Success 201 {object} models.ProjectResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects [post]
// POST /api/projects
// This endpoint requires authentication
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse and validate the request body
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate and prepare graph as TEXT
	var graphNull sql.NullString
	if len(req.Graph) > 0 {
		if !json.Valid(req.Graph) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "graph must be valid JSON"})
			return
		}
		graphNull = sql.NullString{String: string(req.Graph), Valid: true} // store as TEXT
	} else {
		graphNull = sql.NullString{Valid: false}
	}

	// Insert the new project into the database
	query := `
		INSERT INTO projects (name, description, graph, owner_id)
		VALUES (?, ?, ?, ?)
	`
	result, err := h.db.Exec(query, req.Name, req.Description, graphNull, userID)
	if err != nil {
		// Check if the error is due to a duplicate project name for this user
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			c.JSON(http.StatusConflict, gin.H{"error": "Project with this name already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project"})
		return
	}

	// Get the ID of the newly created project
	projectID, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get project ID"})
		return
	}

	// Retrieve the complete project information including owner details
	project, err := h.getProjectWithOwner(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve created project"})
		return
	}

	// Return the created project
	c.JSON(http.StatusCreated, project.ToProjectResponse(true, true))
}

// GetProjects handles getting all projects accessible to the current user
// @Summary Get user projects
// @Description Get project metadata owned by or shared with the authenticated user, including shared users. Use GET /projects/{id} for graph data.
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.ProjectSummaryResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects [get]
// GET /api/projects
// This endpoint requires authentication and returns projects owned by the user
// and projects shared with the user, including the list of shared users for each project
func (h *ProjectHandler) GetProjects(c *gin.Context) {
	// Get the user ID from the context (set by the auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Query for projects owned by the user and projects shared with the user
	query := `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at, p.updated_at,
		       u.id as owner_id, u.username as owner_username, u.email as owner_email
		FROM projects p
		LEFT JOIN users u ON p.owner_id = u.id
		LEFT JOIN project_users pu ON p.id = pu.project_id
		WHERE p.owner_id = ? OR pu.user_id = ?
		ORDER BY p.updated_at DESC
	`
	rows, err := h.db.Query(query, userID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve projects"})
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var project models.Project
		var owner models.User

		// Scan the row data into the project and owner structs (excluding graph for this endpoint)
		err := rows.Scan(
			&project.ID, &project.Name, &project.Description, &project.OwnerID,
			&project.CreatedAt, &project.UpdatedAt,
			&owner.ID, &owner.Username, &owner.Email,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan project data"})
			return
		}

		// Set the owner information
		project.Owner = &owner
		projects = append(projects, project)
	}

	// Convert projects to response format with shared users
	responses := make([]models.ProjectSummaryResponse, len(projects))
	for i, project := range projects {
		// Get shared users for this project
		sharedUsers, err := h.getProjectSharedUsers(project.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve project shared users"})
			return
		}

		// Create response with owner and shared users
		response := project.ToProjectSummaryResponse(true)
		response.SharedUsers = sharedUsers
		responses[i] = response
	}

	// Return the list of projects with shared users
	c.JSON(http.StatusOK, responses)
}

// GetProject handles getting a specific project by ID
// @Summary Get project by ID
// @Description Get a specific project if the user has access to it
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {object} models.ProjectResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id} [get]
// GET /api/projects/:id
// This endpoint requires authentication and the user must have access to the project
func (h *ProjectHandler) GetProject(c *gin.Context) {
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

	// Retrieve the project information
	project, err := h.getProjectWithOwner(projectID)
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve project"})
		}
		return
	}

	// Get the shared users for this project
	sharedUsers, err := h.getProjectSharedUsers(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve project shared users"})
		return
	}

	// Create the response with shared users
	response := project.ToProjectResponse(true, true)
	response.SharedUsers = sharedUsers

	// Return the project
	c.JSON(http.StatusOK, response)
}

// UpdateProject handles updating a project
// @Summary Update project
// @Description Update the name, description or graph as the owner or a user with write access
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param request body UpdateProjectRequest true "Project update request"
// @Success 200 {object} models.ProjectResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id} [put]
// PUT /api/projects/:id
// This endpoint requires authentication and write access to this project
func (h *ProjectHandler) UpdateProject(c *gin.Context) {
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

	// Parse and validate the request body
	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build the update query dynamically based on provided fields
	updates := []string{}
	args := []interface{}{}

	if req.Name != "" {
		updates = append(updates, "name = ?")
		args = append(args, req.Name)
	}

	if req.Description != "" {
		updates = append(updates, "description = ?")
		args = append(args, req.Description)
	}

	if len(req.Graph) > 0 {
		if !json.Valid(req.Graph) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "graph must be valid JSON"})
			return
		}
		updates = append(updates, "graph = ?")
		args = append(args, string(req.Graph)) // store as TEXT
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	// Check the current grant in the UPDATE itself so a downgrade or
	// revocation takes effect even if the editor already opened the project.
	updates = append(updates, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, projectID, userID, userID)
	query := "UPDATE projects SET " + strings.Join(updates, ", ") + `
		WHERE id = ? AND (owner_id = ? OR EXISTS (
			SELECT 1 FROM project_users
			WHERE project_id = projects.id AND user_id = ? AND permission_level = 'write'
		))`
	result, err := h.db.Exec(query, args...)
	if err != nil {
		// Check if the error is due to a duplicate project name for this user
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			c.JSON(http.StatusConflict, gin.H{"error": "Project with this name already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project"})
		return
	}

	rows, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check project update"})
		return
	}
	if rows == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Project write access required"})
		return
	}

	// Retrieve the updated project information
	project, err := h.getProjectWithOwner(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve updated project"})
		return
	}

	// Return the updated project
	c.JSON(http.StatusOK, project.ToProjectResponse(true, true))
}

// DeleteProject handles deleting a project
// @Summary Delete project
// @Description Delete a project if the user is the owner
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {object} models.MessageResponse "Project deleted successfully"
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /projects/{id} [delete]
// DELETE /api/projects/:id
// This endpoint requires authentication and the user must be the project owner
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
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
		c.JSON(http.StatusForbidden, gin.H{"error": "Only project owners can delete projects"})
		return
	}

	// Delete the project (this will also delete related project_users entries due to CASCADE)
	query := "DELETE FROM projects WHERE id = ?"
	result, err := h.db.Exec(query, projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project"})
		return
	}

	// Check if a project was actually deleted
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check deletion result"})
		return
	}

	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}

	// Return success response
	c.JSON(http.StatusOK, models.MessageResponse{Message: "Project deleted successfully"})
}

// Helper methods

// getProjectWithOwner retrieves a project with its owner information
func (h *ProjectHandler) getProjectWithOwner(projectID int64) (*models.Project, error) {
	query := `
		SELECT p.id, p.name, p.description, p.graph, p.owner_id, p.created_at, p.updated_at,
		       u.id, u.username, u.email
		FROM projects p
		LEFT JOIN users u ON p.owner_id = u.id
		WHERE p.id = ?
	`
	var project models.Project
	var owner models.User

	err := h.db.QueryRow(query, projectID).Scan(
		&project.ID, &project.Name, &project.Description, &project.Graph, &project.OwnerID,
		&project.CreatedAt, &project.UpdatedAt,
		&owner.ID, &owner.Username, &owner.Email,
	)
	if err != nil {
		return nil, err
	}

	project.Owner = &owner
	return &project, nil
}

// hasProjectAccess checks if a user has access to a project (either as owner or shared user)
func (h *ProjectHandler) hasProjectAccess(projectID, userID int64) bool {
	query := `
		SELECT COUNT(*) FROM projects p
		LEFT JOIN project_users pu ON p.id = pu.project_id
		WHERE p.id = ? AND (p.owner_id = ? OR pu.user_id = ?)
	`
	var count int
	err := h.db.QueryRow(query, projectID, userID, userID).Scan(&count)
	return err == nil && count > 0
}

// isProjectOwner checks if a user is the owner of a project
func (h *ProjectHandler) isProjectOwner(projectID, userID int64) bool {
	query := "SELECT COUNT(*) FROM projects WHERE id = ? AND owner_id = ?"
	var count int
	err := h.db.QueryRow(query, projectID, userID).Scan(&count)
	return err == nil && count > 0
}

// getProjectSharedUsers retrieves all users with access to a project
func (h *ProjectHandler) getProjectSharedUsers(projectID int64) ([]models.ProjectUserResponse, error) {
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
