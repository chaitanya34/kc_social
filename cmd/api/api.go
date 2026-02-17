package main

import (
	"gin-tutorial/internal/store"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// config holds the configuration settings for the application, such as the server address, timeouts, and database configuration.
type config struct {
	address      string
	ReadTimeout  int
	WriteTimeout int
	IdleTimeout  int
	db           dbconfig
}

// Holds Configuration settings for the database connection, such as the DSN, maximum number of open connections, maximum number of idle connections, and maximum connection lifetime.
type dbconfig struct {
	dsn             string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime int
}

// application serves as the dependency injection container for the application, holding the configuration settings and the storage layer.
type application struct {
	config config
	store  store.Storage
}

func (app *application) mountRoutes() *gin.Engine {

	router := gin.Default()
	v1Group := router.Group("/v1")
	{
		healthGroup := v1Group.Group("/health")
		{
			healthGroup.GET("", healthCheckHandler)
		}

		// API Signatures for Posts Endpoints
		postsGroup := v1Group.Group("/posts")
		{
			postsGroup.GET("", app.getPostsHandler)
			postsGroup.POST("", app.createPostHandler)

		}
	}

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
