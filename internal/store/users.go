package store

import (
	"context"
	"database/sql"
	"gin-tutorial/internal/models"
	"log"
)

type Users struct {
	db *sql.DB
}

func (u *Users) Create(ctx context.Context, user models.User) error {
	log.Println("Creating the user ...")

	query := "INSERT INTO users (name, email, password) VALUES ($1, $2, $3)"
	_, err := u.db.ExecContext(ctx, query, user.Name, user.Email, user.Password)
	if err != nil {
		return err
	}
	return nil
}
