package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq" // Postgres driver registration
)

// LogRepository defines the contract for persisting logs.
type LogRepository interface {
	Insert(ctx context.Context, message string) error
}

// PostgresRepository implements LogRepository for PostgreSQL.
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new repository instance.
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// Insert saves a log message with a timeout context.
func (r *PostgresRepository) Insert(ctx context.Context, message string) error {
	const query = `INSERT INTO logs (message, created_at) VALUES ($1, $2)`

	// Enforce a strict timeout for DB interactions
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if _, err := r.db.ExecContext(ctx, query, message, time.Now()); err != nil {
		return fmt.Errorf("database insert failed: %w", err)
	}

	return nil
}
