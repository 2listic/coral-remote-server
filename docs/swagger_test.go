package docs

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestSwaggerProjectListOmitsGraph(t *testing.T) {
	jsonFile, err := os.ReadFile("swagger.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, document := range map[string][]byte{
		"served": []byte(SwaggerInfo.ReadDoc()),
		"file":   jsonFile,
	} {
		t.Run(name, func(t *testing.T) {
			type schema struct {
				Ref   string  `json:"$ref"`
				Items *schema `json:"items"`
			}
			var spec struct {
				Paths map[string]map[string]struct {
					Responses map[string]struct {
						Schema schema `json:"schema"`
					} `json:"responses"`
				} `json:"paths"`
				Definitions map[string]struct {
					Properties map[string]json.RawMessage `json:"properties"`
				} `json:"definitions"`
			}
			if err := json.Unmarshal(document, &spec); err != nil {
				t.Fatal(err)
			}
			properties := func(s schema) map[string]json.RawMessage {
				t.Helper()
				definition := strings.TrimPrefix(s.Ref, "#/definitions/")
				props := spec.Definitions[definition].Properties
				if len(props) == 0 {
					t.Fatalf("invalid response reference %q", s.Ref)
				}
				return props
			}
			list := spec.Paths["/projects"]["get"].Responses["200"].Schema.Items
			if list == nil {
				t.Fatal("expected an array schema for the project list")
			}
			listProperties := properties(*list)
			for _, name := range []string{"id", "name", "description", "owner_id", "owner", "shared_users", "created_at", "updated_at"} {
				if _, ok := listProperties[name]; !ok {
					t.Errorf("missing list property %q", name)
				}
			}
			if _, ok := listProperties["graph"]; ok {
				t.Error("project list schema includes graph")
			}
			for _, endpoint := range []struct{ path, method, status string }{
				{"/projects", "post", "201"},
				{"/projects/{id}", "get", "200"},
				{"/projects/{id}", "put", "200"},
			} {
				detail := spec.Paths[endpoint.path][endpoint.method].Responses[endpoint.status].Schema
				if _, ok := properties(detail)["graph"]; !ok {
					t.Errorf("%s %s no longer documents graph", endpoint.method, endpoint.path)
				}
			}
		})
	}
}
