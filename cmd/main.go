package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
)

// The entry point for the Go application.
func main() {
    // 1. Initialize the application configuration.
	cfg := config{
		addr: ":8080", // Server listening address
		db: dbConfig{
			dsn: "postgres://user:pass@host:port/dbname", // Placeholder DSN
		},
	}

    // 2. Create the application instance.
	api := application{
		config: cfg,
	}



	// Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
  slog.SetDefault(logger)
    // 3. Start the server.
    // The run and mount methods are defined in api.go
    log.Printf("Starting server on %s", fmt.Sprintf("http://localhost%s", cfg.addr))
	if err := api.run(api.mount()); err != nil {
		slog.Error("Server stop running %s", err)
		// Log.Fatalf logs the error and exits the program immediately.
		log.Fatalf("Server failed to start: %v", err)
		os.Exit(1)
	}
}

// config holds the application's runtime configuration settings.
type config struct {
	addr string
	db   dbConfig
}

// dbConfig holds database connection configuration.
type dbConfig struct {
	dsn string
}