package test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/labstack/echo/v5"
)

var specParam = regexp.MustCompile(`:([A-Za-z_]+)`)

func TestTheSpecListsEveryRouteOfTheRouteTable(t *testing.T) {
	e := handler.GetEcho(echo.Config{})
	handler.PutRoutes(e.Group("/api"), func(next echo.HandlerFunc) echo.HandlerFunc { return next })
	rec := httptest.NewRecorder()
	if err := handler.GetSpec(e.NewContext(httptest.NewRequest(http.MethodGet, "/api/status/spec/spec.json", nil), rec)); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("GetSpec: %d %s", rec.Code, rec.Body.String())
	}
	var document struct {
		OpenAPI string                               `json:"openapi"`
		Paths   map[string]map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatalf("the spec is not json: %v", err)
	}
	if !strings.HasPrefix(document.OpenAPI, "3.") {
		t.Fatalf("the spec is not OpenAPI 3: %q", document.OpenAPI)
	}
	seen := map[string]string{}
	routes := 0
	for _, route := range e.Router().Routes() {
		if route.Method == echo.RouteNotFound {
			continue
		}
		routes++
		path := strings.ReplaceAll(specParam.ReplaceAllString(route.Path, "{$1}"), "/*", "/{path}")
		operation, ok := document.Paths[path][strings.ToLower(route.Method)]
		if !ok {
			t.Errorf("%s %s is in the route table and not in the spec", route.Method, route.Path)
			continue
		}
		id, _ := operation["operationId"].(string)
		if id == "" {
			t.Errorf("%s %s has no operation id", route.Method, route.Path)
			continue
		}
		if held, taken := seen[id]; taken {
			t.Errorf("%s %s and %s share the operation id %s", route.Method, route.Path, held, id)
		}
		seen[id] = route.Method + " " + route.Path
	}
	if routes == 0 || len(seen) != routes {
		t.Fatalf("the spec answers %d operations for %d routes", len(seen), routes)
	}
}
