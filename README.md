# Coral Remote Server

A Go-based REST API server for managing users and projects with sharing capabilities. Built with Gin framework and SQLite database.

For the desktop client and connection instructions, see [Coral](https://github.com/2listic/coral) and the [Coral Remote Server guide](https://2listic.github.io/coral/components/coral-remote-server/).

## Features

- **User Management**: Registration, authentication, and profile management
- **Project Management**: Create, read, update, and delete projects
- **Project Sharing**: Share projects with other users with read/write permissions
- **Web Interface**: Complete frontend with responsive design
- **Authentication**: JWT-based authentication with secure password hashing
- **Database**: SQLite with proper schema and migrations
- **Security**: CORS support, input validation, and SQL injection protection
- **Real-time Updates**: Dynamic content loading and user feedback

## Quick Start

### Prerequisites

- Go 1.21 or higher
- SQLite3

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd coral-remote-server
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build and run:
```bash
go run .
```

The server will start on `http://localhost:8080` by default.

### Running with Docker

You can run the application using Docker Compose without installing Go locally.

1. Start the server:
  ```bash
    docker-compose up -d
  ```

2. To compile the latest changes, rebuild the container with:
  ```bash
    docker-compose up -d --build
  ```

### Web Interface

Visit `http://localhost:8080` to access the web interface:

- **Dashboard**: View and manage all your projects
- **User Registration/Login**: Create account or sign in
- **Project Management**: Create, edit, and delete projects
- **Project Sharing**: Share projects with other users and manage permissions
- **User Profile**: Manage your account information
- **Responsive Design**: Works on desktop and mobile devices

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DB_PATH` | `coral.db` | SQLite database file path |
| `JWT_SECRET` | `your-secret-key-change-this-in-production` | JWT signing secret |
| `GIN_MODE` | `debug` | Gin mode (`debug` or `release`) |

## API Documentation

### Swagger UI
```
http://localhost:8080/swagger/index.html
```

### Update Swagger Documentation

After installing [swaggo](https://github.com/swaggo/swag) run:
```bash
  swag init
```

### Base URL
```
http://localhost:8080/api
```

### Authentication

All protected endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

### Endpoints

#### Health Check
- `GET /alive` - Server health check with database statistics

#### User Management

**Public Endpoints:**
- `POST /api/users/register` - Register a new user
  ```json
  {
    "username": "johndoe",
    "email": "john@example.com",
    "password": "password123"
  }
  ```

- `POST /api/users/login` - User login
  ```json
  {
    "username": "johndoe",
    "password": "password123"
  }
  ```

**Protected Endpoints:**
- `GET /api/users/profile` - Get current user profile
- `PUT /api/users/profile` - Update current user profile
  ```json
  {
    "username": "newusername",
    "email": "newemail@example.com"
  }
  ```

#### Project Management

**Protected Endpoints:**
- `POST /api/projects` - Create a new project
  ```json
  {
    "name": "My Project",
    "description": "Project description"
  }
  ```

- `GET /api/projects` - Get all projects accessible to the user

- `GET /api/projects/:id` - Get a specific project

- `PUT /api/projects/:id` - Update the name, description or graph (owner or user with write access)
  ```json
  {
    "name": "Updated Project Name",
    "description": "Updated description",
    "graph": { "nodes": [], "edges": [] }
  }
  ```

- `DELETE /api/projects/:id` - Delete a project (owner only)

#### Project Sharing

**Protected Endpoints:**
- `POST /api/projects/:id/share` - Share project with a user (owner only)
  ```json
  {
    "user_id": 2,
    "permission_level": "read"
  }
  ```

- `PUT /api/projects/:id/share/:userId` - Update user permission (owner only)
  ```json
  {
    "permission_level": "write"
  }
  ```

- `DELETE /api/projects/:id/share/:userId` - Remove user access (owner only)

- `GET /api/projects/:id/shares` - Get all users with project access

- `GET /api/users/search?q=query` - Search users to share with

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Projects Table
```sql
CREATE TABLE projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    owner_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE(owner_id, name)
);
```

### Project Users Table (Sharing)
```sql
CREATE TABLE project_users (
    project_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    permission_level TEXT NOT NULL CHECK(permission_level IN ('read', 'write')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (project_id, user_id),
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

## Security Features

- **Password Hashing**: Uses bcrypt for secure password storage
- **JWT Authentication**: Stateless authentication with configurable expiration
- **Input Validation**: Comprehensive request validation using Gin binding
- **SQL Injection Protection**: Uses parameterized queries
- **CORS Support**: Configurable CORS headers for web clients
- **Rate Limiting**: Can be easily added with middleware

## Example Usage

### 1. Register a User
```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "email": "alice@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice",
    "password": "password123"
  }'
```

### 3. Create a Project
```bash
curl -X POST http://localhost:8080/api/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "name": "My First Project",
    "description": "A sample project"
  }'
```

### 4. Share Project with Another User
```bash
curl -X POST http://localhost:8080/api/projects/1/share \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "user_id": 2,
    "permission_level": "write"
  }'
```

## Development

### Project Structure
```
coral-remote-server/
├── main.go              # Application entry point
├── go.mod               # Go module file
├── go.sum               # Go dependencies checksum
├── README.md            # This file
├── auth/                # Authentication utilities
│   └── auth.go
├── database/            # Database connection and schema
│   └── database.go
├── handlers/            # HTTP request handlers
│   ├── user_handler.go
│   ├── project_handler.go
│   └── sharing_handler.go
├── middleware/          # HTTP middleware
│   └── middleware.go
├── models/              # Data models and structs
│   └── models.go
└── static/              # Frontend assets
    ├── css/
    │   └── style.css    # Main stylesheet
    ├── js/
    │   ├── api.js       # API utilities
    │   ├── auth.js      # Authentication management
    │   ├── projects.js  # Project management
    │   └── sharing.js   # Project sharing
    └── pages/
        ├── index.html    # Dashboard
        ├── login.html    # Login/Register
        ├── profile.html  # User profile
        └── project.html  # Project detail
```

### Frontend Architecture

The web frontend is built with vanilla JavaScript and modern CSS:

- **Component-based**: Modular JavaScript files for different features
- **Responsive Design**: Mobile-first approach with CSS Grid and Flexbox
- **API Integration**: RESTful API calls with proper error handling
- **State Management**: Client-side authentication and data management
- **User Experience**: Loading states, form validation, and feedback messages
- **Security**: XSS protection and input sanitization

### Running Tests
```bash
go test ./...
```

### Building for Production
```bash
# Set production mode
export GIN_MODE=release
export JWT_SECRET=your-secure-secret-key

# Build the binary
go build -o coral-server .

# Run the server
./coral-server
```

## License

This project is licensed under the MIT License.
