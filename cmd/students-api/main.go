package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.cm/NIRASHA3/students-api/internal/config"
)

func main() {
	//load config
	cfg := config.MustLoad()
	//database setup
	// setup router
	router := http.NewServeMux()
	router.HandleFunc("Get/", func(w http.ResponseWriter, r *http.Request) {
		// Handle GET request
		w.Write([]byte("Welcome to student api"))
	})

	// start server
	server := &http.Server{
		Addr:    cfg.HTTPServer.Address,
		Handler: router,
	}

	slog.Info("Starting server", slog.String("address", cfg.HTTPServer.Address))
	fmt.Printf("Server started %s", cfg.HTTPServer.Address)

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Server failed to start: ", err)
		}
	}()
	<-done

	slog.Info("Shutting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("Server shutdown properly")
}
