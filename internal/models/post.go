package models

import "strconv"

type Post struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	AuthorID  int64  `json:"author_id"`
	CreatedAt string `json:"created_at"`
}

func (p *Post) String() string {
	return p.Title + " by Author ID: " + strconv.Itoa(int(p.AuthorID))
}
