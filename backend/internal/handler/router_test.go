package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/reddeaux/reddeaux/internal/config"
	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/database"
	"github.com/reddeaux/reddeaux/internal/service"
)

func TestOperationalEndpoints(t *testing.T) {
	db, err := database.Open(config.Database{
		Driver:       "sqlite",
		URL:          ":memory:",
		MaxOpenConns: 1,
		MaxIdleConns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cacheProvider, err := cache.Open(config.Cache{Driver: "memory"})
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(service.NewSystem("test", db, cacheProvider), "test", "http://localhost:3000")

	for _, path := range []string{"/healthz", "/readyz", "/api/v1/system/status"} {
		request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, response.Code, response.Body.String())
		}
	}

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/readyz", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var readiness models.ReadinessResponse
	if err := json.NewDecoder(response.Body).Decode(&readiness); err != nil {
		t.Fatal(err)
	}
	if readiness.Database.Status != "ok" || readiness.Cache.Status != "ok" {
		t.Fatalf("readiness = %+v", readiness)
	}
}
