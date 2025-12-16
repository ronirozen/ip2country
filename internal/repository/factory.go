package repository

import (
	"fmt"
)

// NewRepository serves as a Factory for creating the appropriate data source.
// It allows the application to switch storage backends (Mock, SQL, Redis, etc.)
// based on configuration, without changing the business logic.
func NewRepository(dbType string) (GeoRepository, error) {
	switch dbType {
	case "redis":
		// This demonstrates extensibility.
		// If we had a Redis implementation, we would initialize it here:
		// return NewRedisRepository(os.Getenv("REDIS_URL")), nil
		return nil, fmt.Errorf("redis implementation is not yet available")

	case "mock", "":
		// Default fallback for local development or testing
		// We hardcode the filename for now, but it could come from config.
		repo, err := NewCsvMockRepository("data.csv")
		return repo, err

	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}