package app

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/stuwert/femProject/internal/api"
)

// The first question is... Does this Package need a Struct?

type Application struct {
	Logger *log.Logger // You can use pointers
	WorkoutHandler *api.WorkoutHandler
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// stores go here

	// handlers go here

	workoutHandler := api.NewWorkoutHandler()

	app := &Application{
		Logger: logger,
		WorkoutHandler: workoutHandler,
	}

	// Returning a pointer to an application and an error type in the code
	// Nil is a valid error type
	return app, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available\n")
}
