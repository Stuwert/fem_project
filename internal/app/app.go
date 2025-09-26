package app

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// The first question is... Does this Package need a Struct?

type Application struct {
	Logger *log.Logger // You can use pointers
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	app := &Application{
		Logger: logger,
	}

	// Returning a pointer to an application and an error type in the code
	// Nil is a valid error type
	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available\n")
}
