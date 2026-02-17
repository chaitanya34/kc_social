package store

import (
	"context"
	"database/sql"
	"gin-tutorial/internal/models"
)

type Storage struct {
	Posts interface {
		Create(context.Context, models.Post) error
	}
	Users interface {
		Create(context.Context, models.User) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Posts: &Posts{db: db},
		Users: &Users{db: db},
	}
}
