package database

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB holds the database connection
type DB struct {
	*sql.DB
}

// NewDB creates a new database connection and initializes the schema
// This function handles database creation, table initialization, and migrations
func NewDB(dataSourceName string) (*DB, error) {
	// Open the SQLite database connection
	// The driver name "sqlite3" is registered by the import statement above
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	// Test the connection to ensure it's working
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	// Create a new DB instance with our custom methods
	database := &DB{DB: db}

	// Initialize the database schema (create tables if they don't exist)
	if err := database.initSchema(); err != nil {
		return nil, fmt.Errorf("error initializing database schema: %w", err)
	}

	log.Println("Database initialized successfully")
	return database, nil
}

// initSchema creates all necessary tables for the application
// This function is called when the database is first created or when the application starts
func (db *DB) initSchema() error {
	// Create users table - stores user authentication and profile information
	// Each user can own multiple projects and be granted access to other users' projects
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,    -- Unique identifier for each user
		username TEXT UNIQUE NOT NULL,            -- Unique username for login
		email TEXT UNIQUE NOT NULL,               -- Unique email address
		password_hash TEXT NOT NULL,             -- Hashed password (never store plain text!)
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// Create projects table - stores project information and ownership
	// Each project has one owner but can be shared with multiple users
	projectsTable := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,    -- Unique identifier for each project
		name TEXT NOT NULL,                      -- Project name
		description TEXT,                        -- Optional project description
		graph TEXT,                              -- JSON graph data
		owner_id INTEGER NOT NULL,               -- Foreign key to users table (project owner)
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE, -- If user is deleted, their projects are also deleted
		UNIQUE(owner_id, name)                   -- A user cannot have multiple projects with the same name
	);`

	// Create project_users table - many-to-many relationship for project sharing
	// This table allows projects to be shared with multiple users with different permission levels
	projectUsersTable := `
	CREATE TABLE IF NOT EXISTS project_users (
		project_id INTEGER NOT NULL,             -- Foreign key to projects table
		user_id INTEGER NOT NULL,                -- Foreign key to users table
		permission_level TEXT NOT NULL CHECK(permission_level IN ('read', 'write')), -- Permission level: read or write
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (project_id, user_id),       -- Composite primary key (a user can only have one permission level per project)
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE, -- If project is deleted, access is revoked
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,       -- If user is deleted, their access is revoked
		CHECK (permission_level IN ('read', 'write')) -- Ensure only valid permission levels are used
	);`

	// Create indexes for better query performance
	// These indexes will speed up common queries like finding projects by owner or user access
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_projects_owner_id ON projects(owner_id);",
		"CREATE INDEX IF NOT EXISTS idx_project_users_project_id ON project_users(project_id);",
		"CREATE INDEX IF NOT EXISTS idx_project_users_user_id ON project_users(user_id);",
		"CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);",
		"CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);",
	}

	// Execute all table creation statements
	tables := []string{usersTable, projectsTable, projectUsersTable}
	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return fmt.Errorf("error creating table: %w", err)
		}
	}

	// Add graph column to projects table if it doesn't exist (for migration)
	migration := `ALTER TABLE projects ADD COLUMN graph TEXT;`
	if _, err := db.Exec(migration); err != nil {
		// Ignore error if column already exists
		if !strings.Contains(err.Error(), "duplicate column name") &&
			!strings.Contains(err.Error(), "already exists") {
			return fmt.Errorf("error adding graph column: %w", err)
		}
	}

	// Execute all index creation statements
	for _, index := range indexes {
		if _, err := db.Exec(index); err != nil {
			return fmt.Errorf("error creating index: %w", err)
		}
	}

	log.Println("Database schema initialized successfully")
	return nil
}

// UpdateTimestamps updates the updated_at timestamp for a given table and ID
// This is a utility function to keep timestamps consistent across the application
func (db *DB) UpdateTimestamps(table string, id int64) error {
	query := fmt.Sprintf("UPDATE %s SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", table)
	_, err := db.Exec(query, id)
	return err
}

// Close closes the database connection
// This should be called when the application is shutting down
func (db *DB) Close() error {
	return db.DB.Close()
}

// GetDBStats returns basic database statistics for monitoring
func (db *DB) GetDBStats() (map[string]int64, error) {
	stats := make(map[string]int64)

	// Get user count
	var userCount int64
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		return nil, fmt.Errorf("error getting user count: %w", err)
	}
	stats["users"] = userCount

	// Get project count
	var projectCount int64
	err = db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&projectCount)
	if err != nil {
		return nil, fmt.Errorf("error getting project count: %w", err)
	}
	stats["projects"] = projectCount

	// Get project sharing relationships count
	var sharingCount int64
	err = db.QueryRow("SELECT COUNT(*) FROM project_users").Scan(&sharingCount)
	if err != nil {
		return nil, fmt.Errorf("error getting sharing count: %w", err)
	}
	stats["project_shares"] = sharingCount

	return stats, nil
}

// HealthCheck performs a basic health check on the database
// Returns true if the database is responsive, false otherwise
func (db *DB) HealthCheck() bool {
	// Try to execute a simple query to test the connection
	start := time.Now()
	var result int
	err := db.QueryRow("SELECT 1").Scan(&result)
	duration := time.Since(start)

	if err != nil {
		log.Printf("Database health check failed: %v", err)
		return false
	}

	// Log the response time for monitoring
	log.Printf("Database health check passed in %v", duration)
	return result == 1
}
