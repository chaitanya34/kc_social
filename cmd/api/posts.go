package main

import (
	"gin-tutorial/internal/models"

	"github.com/gin-gonic/gin"
)

type createPostRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func (app *application) getPostsHandler(c *gin.Context) {

}

func (app *application) createPostHandler(c *gin.Context) {
	var req createPostRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		WriteErrorResponse(c, 400, "Invalid request body")
		return
	}

	post := models.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorID: 1, // In a real application, you would get this from the authenticated user
	}

	err := app.store.Posts.Create(c, post)
	if err != nil {
		WriteErrorResponse(c, 500, "Failed to create post")
		return
	}

	c.JSON(201, post)
}
