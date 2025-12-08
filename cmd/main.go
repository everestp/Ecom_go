package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/everestp/ecom-go/internal/env"
	"github.com/jackc/pgx/v5"
)

// The entry point for the Go application.
func main() {
	ctx := context.Background()

	// 1. Initialize the application configuration.
	cfg := config{
		addr: ":8080", // Server listening address
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING",
				"postgresql://neondb_owner:npg_k0WD6GpeTSui@ep-dawn-leaf-ad26dewr-pooler.c-2.us-east-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require",
			),
		},
	}

	// Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)
   logger.Info("connected to database", "dsn", cfg.db.dsn)
	// 2. Create the application instance.
	api := application{
		config: cfg,
		db:conn,
	}

	// 3. Start the server.
	log.Printf("Starting server on %s", fmt.Sprintf("http://localhost%s", cfg.addr))
	if err := api.run(api.mount()); err != nil {
		slog.Error("Server stop running %s", err)
		log.Fatalf("Server failed to start: %v", err)
		os.Exit(1)
	}
}
