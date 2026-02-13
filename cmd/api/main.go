package main

import "gin-tutorial/internal/store"

func main() {

	cfg := config{
		address: ":4000",
	}
	sto := store.NewStorage(nil)

	app := &application{
		config: cfg,
		store:  sto,
	}

	router := app.mountRoutes()

	err := app.listenAndServe(router)
	if err != nil {
		panic(err)
	}
}
