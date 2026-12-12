package health_test

import (
	"context"
	"os"
	"testing"

	"github.com/agung/template-go/internal/modules/health"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestRepositoryPingIntegration dijalankan hanya bila TEST_DATABASE_URL diisi.
func TestRepositoryPingIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL untuk menjalankan integration test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("pgxpool.New() error = %v", err)
	}
	defer pool.Close()

	if err := health.NewRepository(pool).Ping(ctx); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}
}
