package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// User represents a user in the system
// Each user can have multiple projects and can be shared on other users' projects
type User struct {
	ID           int64     `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`     // Unique username for login
	Email        string    `json:"email" db:"email"`           // Unique email address
	PasswordHash string    `json:"-" db:"password_hash"`       // Hashed password (hidden in JSON)
	CreatedAt    time.Time `json:"created_at" db:"created_at"` // When the user was created
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"` // Last update timestamp
}

// Project represents a project that can be owned by a user and shared with others
type Project struct {
	ID          int64          `json:"id" db:"id"`
	Name        string         `json:"name" db:"name"`               // Project name
	Description string         `json:"description" db:"description"` // Optional project description
	Graph       sql.NullString `json:"graph" db:"graph"`             // JSON graph data
	OwnerID     int64          `json:"owner_id" db:"owner_id"`       // Foreign key to users table (project owner)
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`   // When the project was created
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`   // Last update timestamp

	// These fields are populated via joins and not stored directly in the projects table
	Owner *User  `json:"owner,omitempty"` // Project owner information (populated via JOIN)
	Users []User `json:"users,omitempty"` // Users with access to this project (populated via JOIN)
}

// ProjectUser represents the many-to-many relationship between projects and users
// This table allows projects to be shared with multiple users
type ProjectUser struct {
	ProjectID       int64     `json:"project_id" db:"project_id"`             // Foreign key to projects table
	UserID          int64     `json:"user_id" db:"user_id"`                   // Foreign key to users table
	PermissionLevel string    `json:"permission_level" db:"permission_level"` // "read" or "write"
	CreatedAt       time.Time `json:"created_at" db:"created_at"`             // When access was granted

	// These fields are populated via joins and not stored directly in the project_users table
	Project *Project `json:"project,omitempty"` // Project information (populated via JOIN)
	User    *User    `json:"user,omitempty"`    // User information (populated via JOIN)
}

// Permission levels for project sharing
const (
	PermissionRead  = "read"  // User can only view the project
	PermissionWrite = "write" // User can modify the project
)

// UserResponse is used for API responses to avoid exposing sensitive data
type UserResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ProjectSummaryResponse is the project metadata returned by the project list.
type ProjectSummaryResponse struct {
	ID          int64                 `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	OwnerID     int64                 `json:"owner_id"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	Owner       *UserResponse         `json:"owner,omitempty"`
	SharedUsers []ProjectUserResponse `json:"shared_users,omitempty"`
}

// ProjectResponse is used for API responses with full project details.
type ProjectResponse struct {
	ProjectSummaryResponse
	Graph json.RawMessage `json:"graph" swaggertype:"object,string" example:"nodes:[],edges:[]"`
}

// ProjectUserResponse represents a user with access to a project
type ProjectUserResponse struct {
	UserID          int64     `json:"user_id"`
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	PermissionLevel string    `json:"permission_level"`
	CreatedAt       time.Time `json:"created_at"`
}

// ToUserResponse converts a User to UserResponse (hides sensitive data)
func (u *User) ToUserResponse() *UserResponse {
	return &UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToProjectResponse converts a Project to ProjectResponse with optional user details and graph
func (p *Project) ToProjectResponse(includeUsers bool, includeGraph bool) *ProjectResponse {
	response := &ProjectResponse{
		ProjectSummaryResponse: p.ToProjectSummaryResponse(includeUsers),
	}
	if includeGraph && p.Graph.Valid {
		response.Graph = json.RawMessage(p.Graph.String)
	}
	return response
}

// ToProjectSummaryResponse converts a Project to a metadata-only response.
func (p *Project) ToProjectSummaryResponse(includeUsers bool) ProjectSummaryResponse {
	response := ProjectSummaryResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		OwnerID:     p.OwnerID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}

	// Include owner information if available
	if p.Owner != nil {
		response.Owner = p.Owner.ToUserResponse()
	}

	// Include shared users if requested and available
	if includeUsers && len(p.Users) > 0 {
		response.SharedUsers = make([]ProjectUserResponse, len(p.Users))
		for i, user := range p.Users {
			response.SharedUsers[i] = ProjectUserResponse{
				UserID:   user.ID,
				Username: user.Username,
				Email:    user.Email,
				// Note: Permission level would need to be populated from ProjectUser relationship
			}
		}
	}

	return response
}

// ScanRow implements the sql.Scanner interface for User (helps with database queries)
func (u *User) ScanRow(row *sql.Rows) error {
	return row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
}

// ScanRow implements the sql.Scanner interface for Project
func (p *Project) ScanRow(row *sql.Rows) error {
	return row.Scan(&p.ID, &p.Name, &p.Description, &p.Graph, &p.OwnerID, &p.CreatedAt, &p.UpdatedAt)
}

// ScanRow implements the sql.Scanner interface for ProjectUser
func (pu *ProjectUser) ScanRow(row *sql.Rows) error {
	return row.Scan(&pu.ProjectID, &pu.UserID, &pu.PermissionLevel, &pu.CreatedAt)
}
