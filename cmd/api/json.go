package main

import "github.com/gin-gonic/gin"

func WriteJSONResponse(c *gin.Context, statusCode int, data any) {
	c.JSON(statusCode, data)
}

func WriteErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{
		"error": message,
	})
}
