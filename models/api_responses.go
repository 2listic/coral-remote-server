package models

// ErrorResponse describes the JSON error emitted by handlers and middleware.
type ErrorResponse struct {
	Error string `json:"error"`
}

// MessageResponse is returned after deleting a project or removing a share.
type MessageResponse struct {
	Message string `json:"message"`
}

// ProjectSharingResponse identifies the collaborator and their current grant
// after creating or updating a project share.
type ProjectSharingResponse struct {
	Message string              `json:"message"`
	User    ProjectUserResponse `json:"user"`
}

// ProjectSharesResponse lists the users with a grant on a project.
type ProjectSharesResponse struct {
	ProjectID   int64                 `json:"project_id"`
	SharedUsers []ProjectUserResponse `json:"shared_users"`
}

// UserSearchResponse returns the search query and matching users.
type UserSearchResponse struct {
	Query string         `json:"query"`
	Users []UserResponse `json:"users"`
}
