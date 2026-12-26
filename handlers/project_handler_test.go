package handlers

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"coral-remote-server/database"
	"coral-remote-server/models"
	"github.com/gin-gonic/gin"
)

func TestProjectWriteGrant(t *testing.T) {
	db, err := database.NewDB(filepath.Join(t.TempDir(), "projects.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
		INSERT INTO users (id, username, email, password_hash) VALUES
			(1, 'owner', 'owner@example.test', ''),
			(2, 'editor', 'editor@example.test', ''),
			(3, 'other', 'other@example.test', '');
		INSERT INTO projects (id, owner_id, name, description) VALUES
			(1, 1, 'Shared', ''), (2, 1, 'Private', '');
	`)
	if err != nil {
		t.Fatal(err)
	}

	const owner, editor, other int64 = 1, 2, 3
	projects := NewProjectHandler(db)
	sharing := NewSharingHandler(db)
	router := gin.New()
	var actor int64
	router.Use(func(c *gin.Context) { c.Set("user_id", actor) })
	router.GET("/projects/:id", projects.GetProject)
	router.PUT("/projects/:id", projects.UpdateProject)
	router.DELETE("/projects/:id", projects.DeleteProject)
	router.POST("/projects/:id/share", sharing.ShareProject)
	router.PUT("/projects/:id/share/:userId", sharing.UpdateProjectPermission)
	router.DELETE("/projects/:id/share/:userId", sharing.UnshareProject)

	request := func(user int64, method, path, body string, want int) []byte {
		t.Helper()
		actor = user
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/projects/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("user %d %s %s: got %d, want %d: %s", user, method, path, w.Code, want, w.Body)
		}
		return w.Body.Bytes()
	}

	const edit = `{"name":"Edited","description":"Saved","graph":{"nodes":[1]},"owner_id":2}`
	const read = `{"permission_level":"read"}`
	const write = `{"permission_level":"write"}`
	denyManagement := func(user int64) {
		t.Helper()
		request(user, "POST", "1/share", `{"user_id":3,"permission_level":"read"}`, 403)
		request(user, "PUT", "1/share/2", read, 403)
		request(user, "DELETE", "1/share/2", "", 403)
		request(user, "DELETE", "1", "", 403)
	}

	request(owner, "POST", "1/share", `{"user_id":2,"permission_level":"read"}`, 201)
	request(other, "GET", "1", "", 403)
	request(other, "PUT", "1", edit, 403)
	denyManagement(other)
	request(editor, "GET", "1", "", 200)
	request(editor, "PUT", "1", edit, 403)
	denyManagement(editor)

	request(owner, "PUT", "1/share/2", write, 200)
	request(editor, "PUT", "1", edit, 200)
	request(editor, "PUT", "2", edit, 403)
	denyManagement(editor)

	request(owner, "PUT", "1/share/2", read, 200)
	request(editor, "PUT", "1", `{"name":"Blocked"}`, 403)
	var saved models.ProjectResponse
	if err := json.Unmarshal(request(owner, "GET", "1", "", 200), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.OwnerID != owner || saved.Name != "Edited" || saved.Description != "Saved" || string(saved.Graph) != `{"nodes":[1]}` {
		t.Fatalf("unexpected saved project: %+v", saved)
	}

	request(owner, "PUT", "1/share/2", write, 200)
	request(owner, "DELETE", "1/share/2", "", 200)
	request(editor, "PUT", "1", edit, 403)
	request(owner, "PUT", "1", `{"description":"Owner edit"}`, 200)
	request(owner, "DELETE", "1", "", 200)
}
