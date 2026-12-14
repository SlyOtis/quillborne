package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SlyOtis/quillborne/internal/handler"
	"github.com/labstack/echo/v5"
)

func TestABodyPastTwoMegabytesIsRefusedExceptByTheRoutesThatCapTheirOwn(t *testing.T) {
	e := echo.New()
	reached := func(ctx *echo.Context) error { return ctx.NoContent(http.StatusOK) }
	api := e.Group("/api", handler.GetBodyLimit())
	api.PUT("/campaign/:id/stash", reached)
	api.POST("/asset", reached)
	api.POST("/asset/:id", reached)
	api.POST("/ai/*", reached)
	send := func(method, path string, size int) int {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(strings.Repeat("x", size))))
		return rec.Code
	}
	if status := send(http.MethodPut, "/api/campaign/ember/stash", 2<<20); status != http.StatusOK {
		t.Fatalf("a body of two megabytes was refused: %d", status)
	}
	if status := send(http.MethodPut, "/api/campaign/ember/stash", 2<<20+1); status != http.StatusRequestEntityTooLarge {
		t.Fatalf("a body past two megabytes answered %d", status)
	}
	for _, path := range []string{"/api/asset", "/api/asset/one", "/api/ai/models/meta/llama/predictions"} {
		if status := send(http.MethodPost, path, 3<<20); status != http.StatusOK {
			t.Fatalf("%s, which caps its own body, was refused at three megabytes: %d", path, status)
		}
	}
}
