// Package health menyediakan pemeriksaan konektivitas database.
package health

import (
	"context"
	"fmt"

	dbgen "github.com/agung/template-go/internal/generated/db"
	"github.com/agung/template-go/internal/platform/database"
)

// Repository hanya membaca status database.
type Repository struct {
	db database.DBTX
}

// NewRepository membuat repository dengan pool atau transaksi.
func NewRepository(db database.DBTX) *Repository {
	return &Repository{db: db}
}

// Ping memastikan database bisa merespons query sederhana.
func (r *Repository) Ping(ctx context.Context) error {
	if _, err := dbgen.New(r.db).Ping(ctx); err != nil {
		return fmt.Errorf("health: ping database: %w", err)
	}
	return nil
}
