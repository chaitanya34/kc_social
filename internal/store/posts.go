package store

import (
	"context"
	"database/sql"
	"log"
)

type Posts struct {
	db *sql.DB
}

func (p *Posts) Create(ctx context.Context) error {
	log.Println("Creating the post ...")
	return nil
}
