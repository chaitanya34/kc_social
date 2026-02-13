package main

func main() {

	cfg := config{
		address: ":4000",
	}

	app := &application{
		config: cfg,
	}

	router := app.mountRoutes()

	err := app.listenAndServe(router)
	if err != nil {
		panic(err)
	}
}
