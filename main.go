package main

// go.mod is the equivalent of package.json in Javascript

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/stuwert/femProject/internal/app"
)

func main() {
	var port int

	flag.IntVar(&port, "port", 8080, "go backend server port")
	flag.Parse()

	app, err := app.NewApplication()

	if err != nil {
		// Will completely exit the application
		// Reserved for situations where this should never occur
		panic(err)
	}

	app.Logger.Println("we are running our app")

	http.HandleFunc("/health", HealthCheck)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	err = server.ListenAndServe()

	if err != nil {
		app.Logger.Fatal(err)
	}
}
