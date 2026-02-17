package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func healthCheckHandler(c *gin.Context) {

	data := map[string]string{
		"status": "ok",
	}
	WriteJSONResponse(c, http.StatusOK, data)
}
