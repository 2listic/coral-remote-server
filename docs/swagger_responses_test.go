package docs

import (
	"encoding/json"
	"testing"

	"github.com/swaggo/swag"
)

type responseSchema struct {
	Ref        string                    `json:"$ref"`
	Type       string                    `json:"type"`
	Properties map[string]responseSchema `json:"properties"`
	Items      *responseSchema           `json:"items"`
}

func TestSwaggerResponseSchemas(t *testing.T) {
	// Read the registered spec that gin-swagger actually serves, not just the
	// checked-in JSON. A stale generated Go file would otherwise go unnoticed.
	body, err := swag.ReadDoc()
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Responses map[string]struct {
				Schema responseSchema `json:"schema"`
			} `json:"responses"`
		} `json:"paths"`
		Definitions map[string]responseSchema `json:"definitions"`
	}
	if err := json.Unmarshal([]byte(body), &spec); err != nil {
		t.Fatal(err)
	}

	for _, want := range []struct {
		path, method, status, model string
	}{
		{"/projects/{id}/share", "post", "201", "ProjectSharingResponse"},
		{"/projects/{id}/share/{userId}", "put", "200", "ProjectSharingResponse"},
		{"/projects/{id}/share/{userId}", "put", "400", "ErrorResponse"},
		{"/projects/{id}/share/{userId}", "put", "401", "ErrorResponse"},
		{"/projects/{id}/share/{userId}", "delete", "200", "MessageResponse"},
		{"/projects/{id}", "delete", "200", "MessageResponse"},
		{"/projects/{id}/shares", "get", "200", "ProjectSharesResponse"},
		{"/users/search", "get", "200", "UserSearchResponse"},
	} {
		got := spec.Paths[want.path][want.method].Responses[want.status].Schema.Ref
		if expected := "#/definitions/models." + want.model; got != expected {
			t.Errorf("%s %s [%s]: schema ref %q, want %q", want.method, want.path, want.status, got, expected)
		}
	}

	for _, want := range []struct {
		model, property, typ, reference string
	}{
		{"ErrorResponse", "error", "string", ""},
		{"MessageResponse", "message", "string", ""},
		{"ProjectSharingResponse", "message", "string", ""},
		{"ProjectSharingResponse", "user", "", "ProjectUserResponse"},
		{"ProjectSharesResponse", "project_id", "integer", ""},
		{"ProjectSharesResponse", "shared_users", "array", "ProjectUserResponse"},
		{"UserSearchResponse", "query", "string", ""},
		{"UserSearchResponse", "users", "array", "UserResponse"},
	} {
		got := spec.Definitions["models."+want.model].Properties[want.property]
		if got.Type != want.typ {
			t.Errorf("%s.%s: type %q, want %q", want.model, want.property, got.Type, want.typ)
		}
		if want.reference != "" {
			ref := got.Ref
			if got.Items != nil {
				ref = got.Items.Ref
			}
			if expected := "#/definitions/models." + want.reference; ref != expected {
				t.Errorf("%s.%s: ref %q, want %q", want.model, want.property, ref, expected)
			}
		}
	}
}
