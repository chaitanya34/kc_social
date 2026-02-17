package db

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

// NewDB creates a new instance of DB with the provided data source name (DSN) and connection settings.
func NewDB(dsn string, maxOpenConns, maxIdleConns, connMaxLifetime int) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(time.Duration(connMaxLifetime) * time.Minute)

	ctx := context.Background()

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctxTimeout); err != nil {
		return nil, err
	}

	return db, nil
}
