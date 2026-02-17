package store

import (
	"context"
	"database/sql"
	"gin-tutorial/internal/models"
	"log"
)

type Posts struct {
	db *sql.DB
}

func (p *Posts) Create(ctx context.Context, post models.Post) error {
	log.Println("Creating the post ...")

	query := "INSERT INTO posts (title, content, author_id) VALUES ($1, $2, $3)"

	_, err := p.db.ExecContext(ctx, query, post.Title, post.Content, post.AuthorID)
	if err != nil {
		return err
	}
	return nil
}
