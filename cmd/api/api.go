package main

import (
	"gin-tutorial/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type config struct {
	address      string
	ReadTimeout  int
	WriteTimeout int
	IdleTimeout  int
}

type application struct {
	config config
	store  store.Storage
}

func (app *application) mountRoutes() *gin.Engine {

	router := gin.Default()
	healthGroup := router.Group("/health")
	healthGroup.GET("", healthCheckHandler)
	// router.GET("/health", healthCheckHandler)

	return router
}

func (app *application) listenAndServe(router *gin.Engine) error {

	serv := &http.Server{
		Addr:         app.config.address,
		Handler:      router,
		ReadTimeout:  time.Duration(app.config.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(app.config.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(app.config.IdleTimeout) * time.Second,
	}

	return serv.ListenAndServe()
}
