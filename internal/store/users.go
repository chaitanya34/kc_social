package store

import (
	"context"
	"database/sql"
	"log"
)

type Users struct {
	db *sql.DB
}

func (u *Users) Create(ctx context.Context) error {
	log.Println("Creating the user ...")
	return nil
}
