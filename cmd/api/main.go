package main

import (
	"gin-tutorial/internal/db"
	"gin-tutorial/internal/env"
	"gin-tutorial/internal/store"
	"log"
)

func main() {
	dbcfg := dbconfig{
		dsn:             env.GetString("DB_DSN", "postgres://admin:12345@localhost:5432/social?sslmode=disable"),
		maxOpenConns:    env.GetInt("DB_MAX_OPEN_CONNS", 25),
		maxIdleConns:    env.GetInt("DB_MAX_IDLE_CONNS", 25),
		connMaxLifetime: env.GetInt("DB_CONN_MAX_LIFETIME", 5),
	}

	db, err := db.NewDB(dbcfg.dsn,
		dbcfg.maxOpenConns,
		dbcfg.maxIdleConns,
		dbcfg.connMaxLifetime,
	)
	if err != nil {
		log.Panic("Unable to connect to database ", err)
	}

	defer db.Close()

	cfg := config{
		address:      ":4000",
		ReadTimeout:  10,
		WriteTimeout: 10,
		IdleTimeout:  120,
		db:           dbcfg,
	}
	sto := store.NewStorage(db)

	app := &application{
		config: cfg,
		store:  sto,
	}

	router := app.mountRoutes()

	err = app.listenAndServe(router)
	if err != nil {
		panic(err)
	}
}
