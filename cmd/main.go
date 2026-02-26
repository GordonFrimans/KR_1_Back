// This example demonstrates how to serve static files from your filesystem.
//
// Boot the server:
//
//	$ go run main.go
//
// Client requests:
//
//	$ curl http://localhost:3333/files/
//	<pre>
//	<a href="notes.txt">notes.txt</a>
//	</pre>
//
//	$ curl http://localhost:3333/files/notes.txt
//	Notessszzz
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	dbjson "main/dbJson"
	"main/handlers"
	"main/logger"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	server := &http.Server{Addr: "0.0.0.0:8767", Handler: service()}
	logger, err := logger.NewLogger("StdoutLogger")
	if err != nil {
		os.Exit(122)
	}
	// Create context that listens for the interrupt signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Run server in the background
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Log("ERR", fmt.Sprintln(err))
		}
	}()

	// Listen for the interrupt signal
	<-ctx.Done()

	// Create shutdown context with 30-second timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Trigger graceful shutdown
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Log("ERR", fmt.Sprintln(err))
	}
}

func service() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	logger, err := logger.NewLogger("StdoutLogger")
	if err != nil {
		os.Exit(123)
	}

	db := dbjson.NewUsersStorage()
	userHandler := handlers.NewUserHandler(db, logger)

	r.Post("/users", userHandler.CreateUser)

	r.Get("/users/{id}", userHandler.GetUser)
	r.Get("/users", userHandler.GetUsers)

	r.Delete("/users/{id}", userHandler.DeleteUserByID)

	//--------------------
	r.Post("/feedback", userHandler.FeedBackHandler)
	r.Get("/", userHandler.DefaultHandler)
	r.Post("/calculate", userHandler.CalculateHandler)
	r.Get("/index.html", userHandler.ServerFile)
	r.NotFound(handlers.NotFoundHandler)

	return r
}
