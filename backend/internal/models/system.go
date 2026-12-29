package models

import "time"

type HealthResponse struct {
	Status string `json:"status"`
	Mode   string `json:"mode,omitempty"`
}

type ReadinessResponse struct {
	Status   string            `json:"status"`
	Database ComponentResponse `json:"database"`
	Cache    ComponentResponse `json:"cache"`
}

type ComponentResponse struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type SystemStatus struct {
	Environment   string    `json:"environment"`
	Database      string    `json:"database"`
	Cache         string    `json:"cache"`
	DatabaseReady bool      `json:"databaseReady"`
	CacheReady    bool      `json:"cacheReady"`
	CheckedAt     time.Time `json:"checkedAt"`
}
