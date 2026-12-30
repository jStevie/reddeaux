package service

import (
	"context"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/provider/cache"
	"github.com/reddeaux/reddeaux/internal/provider/database"
)

type SystemService struct {
	environment string
	db          database.Store
	cache       cache.Provider
	timeout     time.Duration
}

func NewSystem(environment string, db database.Store, cacheProvider cache.Provider) *SystemService {
	return &SystemService{
		environment: environment,
		db:          db,
		cache:       cacheProvider,
		timeout:     3 * time.Second,
	}
}

func (s *SystemService) Readiness(ctx context.Context) models.ReadinessResponse {
	checkCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	response := models.ReadinessResponse{
		Status:   "ok",
		Database: models.ComponentResponse{Status: "ok"},
		Cache:    models.ComponentResponse{Status: "ok"},
	}
	if err := s.db.PingContext(checkCtx); err != nil {
		response.Status = "error"
		response.Database = componentError(err)
	}
	if err := s.cache.Ping(checkCtx); err != nil {
		response.Status = "error"
		response.Cache = componentError(err)
	}
	return response
}

func (s *SystemService) Status(ctx context.Context) models.SystemStatus {
	readiness := s.Readiness(ctx)
	return models.SystemStatus{
		Environment:   s.environment,
		Database:      s.db.DriverName(),
		Cache:         s.cache.Name(),
		DatabaseReady: readiness.Database.Status == "ok",
		CacheReady:    readiness.Cache.Status == "ok",
		CheckedAt:     time.Now().UTC(),
	}
}

func componentError(_ error) models.ComponentResponse {
	return models.ComponentResponse{Status: "error", Error: "dependency unavailable"}
}
